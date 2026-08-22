package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type requestExportInput struct {
	ProjectID         domain.ID           `json:"project_id" validate:"required"`
	Format            domain.ExportFormat `json:"format" validate:"required,oneof=csv json"`
	Fields            []string            `json:"fields" validate:"required,min=1,max=20"`
	GlyphIDs          []domain.ID         `json:"glyph_ids" validate:"required,min=1,max=1000"`
	Purpose           string              `json:"purpose" validate:"required,max=1000"`
	IncludeRestricted bool                `json:"include_restricted"`
}

func (h *Handler) RequestExport(c *gin.Context) {
	var input requestExportInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	export, err := h.exports.Request(c.Request.Context(), request, application.RequestExportCommand{ProjectID: input.ProjectID, Format: input.Format, Fields: input.Fields, GlyphIDs: input.GlyphIDs, Purpose: input.Purpose, IncludeRestricted: input.IncludeRestricted})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusAccepted, export)
}

func (h *Handler) ProcessExport(c *gin.Context) {
	export, err := h.exports.Process(c.Request.Context(), domain.ID(c.Param("id")))
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, export)
}
