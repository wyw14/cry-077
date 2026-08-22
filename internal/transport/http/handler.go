package httptransport

import (
	"errors"
	"net/http"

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
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", "服务内部错误"
	fields := []domain.FieldViolation{}
	var validationError *domain.ValidationError
	var conflictError *domain.ConflictError
	switch {
	case errors.As(err, &validationError):
		status, code, message, fields = http.StatusBadRequest, validationError.Code, validationError.Message, validationError.Violations
	case errors.As(err, &conflictError):
		status, code, message = http.StatusConflict, "VERSION_CONFLICT", conflictError.Error()
	case errors.Is(err, domain.ErrNotFound):
		status, code, message = http.StatusNotFound, "NOT_FOUND", "资源不存在"
	case errors.Is(err, domain.ErrForbidden):
		status, code, message = http.StatusForbidden, "FORBIDDEN", "没有执行该操作的权限"
	case errors.Is(err, domain.ErrDuplicate):
		status, code, message = http.StatusConflict, "DUPLICATE", "资源已存在"
	case errors.Is(err, domain.ErrInvalidTransition):
		status, code, message = http.StatusConflict, "INVALID_TRANSITION", err.Error()
	case errors.Is(err, contextCanceled):
		status, code, message = 499, "REQUEST_CANCELLED", "请求已取消"
	case errors.Is(err, contextDeadline):
		status, code, message = http.StatusGatewayTimeout, "REQUEST_TIMEOUT", "请求处理超时"
	}
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message, "fields": fields, "request_id": middleware.RequestID(c.Request.Context())}})
}

func writeData(c *gin.Context, status int, data any) { c.JSON(status, gin.H{"data": data}) }
