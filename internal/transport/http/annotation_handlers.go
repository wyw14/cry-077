package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type createAnnotationInput struct {
	GlyphID domain.ID             `json:"glyph_id" validate:"required"`
	Type    domain.AnnotationType `json:"type" validate:"required,oneof=shape reading meaning provenance"`
}

func (h *Handler) CreateAnnotation(c *gin.Context) {
	var input createAnnotationInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	annotation, err := h.annotations.CreateDraft(c.Request.Context(), request, input.GlyphID, input.Type)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusCreated, annotation)
}

type evidenceInput struct {
	Kind         domain.EvidenceKind `json:"kind" validate:"required,oneof=citation image parallel counter"`
	Title        string              `json:"title" validate:"required,max=300"`
	Reference    string              `json:"reference" validate:"required,max=500"`
	Excerpt      string              `json:"excerpt" validate:"required,max=5000"`
	Reliability  domain.Reliability  `json:"reliability" validate:"required,oneof=unknown low medium high"`
	AttachmentID *domain.ID          `json:"attachment_id"`
}

type candidateInput struct {
	ID          domain.ID          `json:"id"`
	Reading     string             `json:"reading" validate:"required,max=200"`
	Meaning     string             `json:"meaning" validate:"required,max=2000"`
	Uncertainty domain.Uncertainty `json:"uncertainty" validate:"required,oneof=certain probable doubtful unknown"`
	EvidenceIDs []domain.ID        `json:"evidence_ids" validate:"required,min=1,max=50"`
}

type saveDraftInput struct {
	Candidates []candidateInput `json:"candidates" validate:"required,min=1,max=30,dive"`
	Evidence   []evidenceInput  `json:"evidence" validate:"required,min=1,max=100,dive"`
	Notes      string           `json:"notes" validate:"max=10000"`
	Version    domain.Version   `json:"version" validate:"required,min=1"`
}

func (h *Handler) SaveDraft(c *gin.Context) {
	var input saveDraftInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	candidates := make([]domain.CandidateMeaning, 0, len(input.Candidates))
	for _, value := range input.Candidates {
		candidates = append(candidates, domain.CandidateMeaning{ID: value.ID, Reading: value.Reading, Meaning: value.Meaning, Uncertainty: value.Uncertainty, EvidenceIDs: value.EvidenceIDs})
	}
	evidence := make([]domain.Evidence, 0, len(input.Evidence))
	for _, value := range input.Evidence {
		evidence = append(evidence, domain.Evidence{Kind: value.Kind, Title: value.Title, Reference: value.Reference, Excerpt: value.Excerpt, Reliability: value.Reliability, AttachmentID: value.AttachmentID})
	}
	annotation, err := h.annotations.SaveDraft(c.Request.Context(), request, application.SaveDraftCommand{AnnotationID: domain.ID(c.Param("id")), Candidates: candidates, Evidence: evidence, Notes: input.Notes, Expected: input.Version})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, annotation)
}

type versionInput struct {
	Version domain.Version `json:"version" validate:"required,min=1"`
}

func (h *Handler) SubmitAnnotation(c *gin.Context) {
	var input versionInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	annotation, err := h.annotations.Submit(c.Request.Context(), request, application.SubmitAnnotationCommand{AnnotationID: domain.ID(c.Param("id")), Expected: input.Version})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, annotation)
}
