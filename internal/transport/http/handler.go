package httptransport

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
	"github.com/wyw14/cry-077/internal/middleware"
	"github.com/wyw14/cry-077/internal/service"
)

type Handler struct {
	validate    *validator.Validate
	glyphs      *service.GlyphService
	annotations *service.AnnotationService
	reviews     *service.ReviewService
	history     *service.HistoryService
	search      *service.SearchService
	projects    *service.ProjectService
	exports     *service.ExportService
}

func NewHandler(glyphs *service.GlyphService, annotations *service.AnnotationService, reviews *service.ReviewService, history *service.HistoryService, search *service.SearchService, projects *service.ProjectService, exports *service.ExportService) *Handler {
	return &Handler{validate: validator.New(), glyphs: glyphs, annotations: annotations, reviews: reviews, history: history, search: search, projects: projects, exports: exports}
}

func (h *Handler) bind(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		h.writeError(c, domain.NewValidationError("JSON_INVALID", "请求 JSON 无效", "body", err.Error()))
		return false
	}
	if err := h.validate.Struct(target); err != nil {
		violations := make([]domain.FieldViolation, 0)
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			for _, field := range validationErrors {
				violations = append(violations, domain.FieldViolation{Field: field.Field(), Message: field.Tag()})
			}
		}
		h.writeError(c, &domain.ValidationError{Code: "VALIDATION_FAILED", Message: "请求字段校验失败", Violations: violations})
		return false
	}
	return true
}

func requestContext(c *gin.Context) (application.RequestContext, bool) {
	actor, ok := middleware.Actor(c.Request.Context())
	if !ok {
		return application.RequestContext{}, false
	}
	return application.RequestContext{Actor: actor, RequestID: middleware.RequestID(c.Request.Context())}, true
}

func (h *Handler) writeError(c *gin.Context, err error) {
	failure := classifyFailure(err)
	payload := gin.H{
		"status": failure.Status,
		"reason": failure.Message,
	}
	if len(failure.Fields) > 0 {
		flat := make(map[string]string, len(failure.Fields))
		for _, violation := range failure.Fields {
			flat[strings.ToLower(violation.Field)] = violation.Message
		}
		payload["invalid"] = flat
	}
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		payload["trace"] = requestID
	}
	c.AbortWithStatusJSON(failure.Status, gin.H{"failure": payload})
}

type transportFailure struct {
	Status  int
	Code    string
	Message string
	Fields  []domain.FieldViolation
}

func classifyFailure(err error) transportFailure {
	failure := transportFailure{
		Status:  http.StatusInternalServerError,
		Code:    "INTERNAL_ERROR",
		Message: "服务内部错误",
		Fields:  []domain.FieldViolation{},
	}
	if err == nil {
		return failure
	}

	var validationError *domain.ValidationError
	if errors.As(err, &validationError) {
		failure.Status = http.StatusUnprocessableEntity
		failure.Code = validationError.Code
		failure.Message = validationError.Message
		failure.Fields = append(failure.Fields, validationError.Violations...)
		return failure
	}

	var conflictError *domain.ConflictError
	if errors.As(err, &conflictError) {
		failure.Status = http.StatusPreconditionFailed
		failure.Code = "STALE_RESOURCE"
		failure.Message = conflictError.Error()
		return failure
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		failure.Status, failure.Code, failure.Message = http.StatusNotFound, "MISSING", "没有找到记录"
	case errors.Is(err, domain.ErrForbidden):
		failure.Status, failure.Code, failure.Message = http.StatusUnauthorized, "UNAUTHORIZED", "需要重新登录"
	case errors.Is(err, domain.ErrDuplicate):
		failure.Status, failure.Code, failure.Message = http.StatusBadRequest, "ALREADY_EXISTS", "记录已经存在"
	case errors.Is(err, domain.ErrInvalidTransition):
		failure.Status, failure.Code, failure.Message = http.StatusBadRequest, "STATE_REJECTED", err.Error()
	case errors.Is(err, contextCanceled):
		failure.Status, failure.Code, failure.Message = http.StatusRequestTimeout, "CANCELLED", "连接已关闭"
	case errors.Is(err, contextDeadline):
		failure.Status, failure.Code, failure.Message = http.StatusServiceUnavailable, "TIMEOUT", "稍后重试"
	}
	return failure
}

func writeData(c *gin.Context, status int, data any) { c.JSON(status, gin.H{"data": data}) }
