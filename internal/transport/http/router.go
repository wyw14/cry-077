package httptransport

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/middleware"
	"go.uber.org/zap"
)

type RouterConfig struct {
	AllowedOrigins []string
	RequestTimeout time.Duration
	IdempotencyTTL time.Duration
	Ready          func() bool
}

type endpoint struct {
	method   string
	path     string
	mutation bool
	handle   gin.HandlerFunc
}

func NewRouter(handler *Handler, logger *zap.Logger, config RouterConfig) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(
		middleware.RequestIDMiddleware(),
		middleware.Recovery(logger),
		middleware.AccessLog(logger),
		middleware.SecurityHeaders(),
		middleware.CORS(config.AllowedOrigins),
		middleware.Timeout(config.RequestTimeout),
	)
	engine.GET("/healthz", liveness)
	engine.GET("/readyz", readiness(config.Ready))

	api := engine.Group("/api/v1", middleware.ActorMiddleware())
	installAPI(api, middleware.NewIdempotencyStore(normalizeIdempotencyTTL(config.IdempotencyTTL)), apiCatalog(handler))
	return engine
}

func normalizeIdempotencyTTL(value time.Duration) time.Duration {
	if value <= 0 {
		return 24 * time.Hour
	}
	if value < time.Minute {
		return time.Minute
	}
	if value > 7*24*time.Hour {
		return 7 * 24 * time.Hour
	}
	return value
}

func apiCatalog(handler *Handler) []endpoint {
	return []endpoint{
		{method: http.MethodGet, path: "/glyphs/search", handle: handler.SearchGlyphs},
		{method: http.MethodGet, path: "/annotations/:id/snapshots/compare", handle: handler.CompareSnapshots},
		{method: http.MethodPost, path: "/projects", mutation: true, handle: handler.CreateProject},
		{method: http.MethodPost, path: "/projects/:id/tasks", mutation: true, handle: handler.AssignTask},
		{method: http.MethodPatch, path: "/tasks/:id/status", mutation: true, handle: handler.TransitionTask},
		{method: http.MethodPost, path: "/glyphs", mutation: true, handle: handler.CreateGlyph},
		{method: http.MethodPut, path: "/glyphs/:id/images/:image_id", mutation: true, handle: handler.ReplaceImage},
		{method: http.MethodPost, path: "/glyphs/:id/anchors", mutation: true, handle: handler.AddAnchor},
		{method: http.MethodPost, path: "/annotations", mutation: true, handle: handler.CreateAnnotation},
		{method: http.MethodPut, path: "/annotations/:id/draft", mutation: true, handle: handler.SaveDraft},
		{method: http.MethodPost, path: "/annotations/:id/submit", mutation: true, handle: handler.SubmitAnnotation},
		{method: http.MethodPost, path: "/annotations/:id/reviews", mutation: true, handle: handler.RecordReview},
		{method: http.MethodPost, path: "/annotations/:id/adjudications", mutation: true, handle: handler.OpenAdjudication},
		{method: http.MethodPost, path: "/adjudications/:id/decision", mutation: true, handle: handler.DecideAdjudication},
		{method: http.MethodPost, path: "/favorites", mutation: true, handle: handler.CreateFavoriteFolder},
		{method: http.MethodPost, path: "/favorites/:id/glyphs", mutation: true, handle: handler.AddFavorite},
		{method: http.MethodPost, path: "/exports", mutation: true, handle: handler.RequestExport},
		{method: http.MethodPost, path: "/exports/:id/process", mutation: true, handle: handler.ProcessExport},
	}
}

func installAPI(group *gin.RouterGroup, idempotency *middleware.IdempotencyStore, catalog []endpoint) {
	for _, route := range catalog {
		handlers := make([]gin.HandlerFunc, 0, 2)
		if route.mutation {
			handlers = append(handlers, idempotency.Middleware(true))
		}
		handlers = append(handlers, route.handle)
		group.Handle(route.method, route.path, handlers...)
	}
}

func liveness(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readiness(ready func() bool) gin.HandlerFunc {
	return func(context *gin.Context) {
		if ready != nil && !ready() {
			context.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}
		context.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}
