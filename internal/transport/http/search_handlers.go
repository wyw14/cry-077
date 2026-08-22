package httptransport

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
	"github.com/wyw14/cry-077/internal/middleware"
)

func (h *Handler) SearchGlyphs(c *gin.Context) {
	actor, _ := middleware.Actor(c.Request.Context())
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	projectIDs := splitIDs(c.Query("project_ids"))
	filter := domain.GlyphSearchFilter{
		Query: c.Query("query"), ProjectIDs: projectIDs, Scripts: split(c.Query("scripts")), Eras: split(c.Query("eras")),
		Reliabilities: reliabilityValues(c.Query("reliabilities")), AnnotationStates: annotationStatusValues(c.Query("annotation_states")),
		OnlyFavorites: c.Query("only_favorites") == "true",
	}
	result, err := h.search.Search(c.Request.Context(), application.SearchGlyphsQuery{Actor: actor, Filter: filter, Page: domain.PageRequest{Page: page, PageSize: size, SortBy: c.DefaultQuery("sort_by", "updated_at"), Direction: domain.SortDirection(c.DefaultQuery("direction", "desc"))}})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, result)
}

type favoriteFolderInput struct {
	Name string `json:"name" validate:"required,max=100"`
}

func (h *Handler) CreateFavoriteFolder(c *gin.Context) {
	var input favoriteFolderInput
	if !h.bind(c, &input) {
		return
	}
	actor, _ := middleware.Actor(c.Request.Context())
	folder, err := h.search.CreateFolder(c.Request.Context(), actor, input.Name)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusCreated, folder)
}

type addFavoriteInput struct {
	GlyphID domain.ID      `json:"glyph_id" validate:"required"`
	Version domain.Version `json:"version" validate:"required,min=1"`
}

func (h *Handler) AddFavorite(c *gin.Context) {
	var input addFavoriteInput
	if !h.bind(c, &input) {
		return
	}
	actor, _ := middleware.Actor(c.Request.Context())
	folder, err := h.search.AddFavorite(c.Request.Context(), actor, domain.ID(c.Param("id")), input.GlyphID, input.Version)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, folder)
}

func split(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if clean := strings.TrimSpace(part); clean != "" {
			result = append(result, clean)
		}
	}
	return result
}
func splitIDs(value string) []domain.ID {
	values := split(value)
	result := make([]domain.ID, len(values))
	for index, item := range values {
		result[index] = domain.ID(item)
	}
	return result
}

func reliabilityValues(value string) []domain.Reliability {
	values := split(value)
	result := make([]domain.Reliability, len(values))
	for index, item := range values {
		result[index] = domain.Reliability(item)
	}
	return result
}

func annotationStatusValues(value string) []domain.AnnotationStatus {
	values := split(value)
	result := make([]domain.AnnotationStatus, len(values))
	for index, item := range values {
		result[index] = domain.AnnotationStatus(item)
	}
	return result
}
