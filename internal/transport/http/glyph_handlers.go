package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type sourceInput struct {
	Title       string             `json:"title" validate:"required,max=200"`
	Repository  string             `json:"repository" validate:"max=200"`
	Shelfmark   string             `json:"shelfmark" validate:"max=120"`
	Era         string             `json:"era" validate:"max=120"`
	Page        string             `json:"page" validate:"max=80"`
	Reliability domain.Reliability `json:"reliability" validate:"required,oneof=unknown low medium high"`
	Copyright   string             `json:"copyright" validate:"required,max=500"`
}

type createGlyphInput struct {
	ProjectID   domain.ID     `json:"project_id" validate:"required"`
	Canonical   string        `json:"canonical" validate:"required,max=64"`
	Script      string        `json:"script" validate:"required,max=80"`
	Era         string        `json:"era" validate:"max=120"`
	Description string        `json:"description" validate:"max=2000"`
	Sources     []sourceInput `json:"sources" validate:"max=20,dive"`
}

func (h *Handler) CreateGlyph(c *gin.Context) {
	var input createGlyphInput
	if !h.bind(c, &input) {
		return
	}
	request, ok := requestContext(c)
	if !ok {
		h.writeError(c, domain.ErrForbidden)
		return
	}
	sources := make([]domain.SourceReference, 0, len(input.Sources))
	for _, source := range input.Sources {
		sources = append(sources, domain.SourceReference{Title: source.Title, Repository: source.Repository, Shelfmark: source.Shelfmark, Era: source.Era, Page: source.Page, Reliability: source.Reliability, Copyright: source.Copyright})
	}
	glyph, err := h.glyphs.Create(c.Request.Context(), request, application.CreateGlyphCommand{ProjectID: input.ProjectID, Canonical: input.Canonical, Script: input.Script, Era: input.Era, Description: input.Description, Sources: sources})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusCreated, glyph)
}

type replaceImageInput struct {
	StorageKey string         `json:"storage_key" validate:"required,max=500"`
	MediaType  string         `json:"media_type" validate:"required,oneof=image/png image/jpeg image/webp"`
	Width      int            `json:"width" validate:"required,min=1,max=50000"`
	Height     int            `json:"height" validate:"required,min=1,max=50000"`
	Checksum   string         `json:"checksum" validate:"required,len=64,hexadecimal"`
	Version    domain.Version `json:"version" validate:"required,min=1"`
}

func (h *Handler) ReplaceImage(c *gin.Context) {
	var input replaceImageInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	glyph, err := h.glyphs.ReplaceImage(c.Request.Context(), request, application.ReplaceImageCommand{GlyphID: domain.ID(c.Param("id")), ImageID: domain.ID(c.Param("image_id")), StorageKey: input.StorageKey, MediaType: input.MediaType, Width: input.Width, Height: input.Height, Checksum: input.Checksum, Expected: input.Version})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, glyph)
}

type addAnchorInput struct {
	ImageID domain.ID      `json:"image_id" validate:"required"`
	X       float64        `json:"x" validate:"gte=0,lte=1"`
	Y       float64        `json:"y" validate:"gte=0,lte=1"`
	Width   float64        `json:"width" validate:"gt=0,lte=1"`
	Height  float64        `json:"height" validate:"gt=0,lte=1"`
	Scale   float64        `json:"scale" validate:"gt=0,lte=100"`
	Version domain.Version `json:"version" validate:"required,min=1"`
}

func (h *Handler) AddAnchor(c *gin.Context) {
	var input addAnchorInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	glyph, err := h.glyphs.AddAnchor(c.Request.Context(), request, domain.ID(c.Param("id")), domain.Anchor{ImageID: input.ImageID, X: input.X, Y: input.Y, Width: input.Width, Height: input.Height, Scale: input.Scale}, input.Version)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusCreated, glyph)
}
