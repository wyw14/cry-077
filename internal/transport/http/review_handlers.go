package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type reviewInput struct {
	Recommendation domain.ReviewRecommendation `json:"recommendation" validate:"required,oneof=approve return dispute"`
	CandidateIDs   []domain.ID                 `json:"candidate_ids" validate:"max=30"`
	Evidence       []evidenceInput             `json:"evidence" validate:"max=30,dive"`
	Comment        string                      `json:"comment" validate:"required,max=5000"`
	Version        domain.Version              `json:"version" validate:"required,min=1"`
}

func (h *Handler) RecordReview(c *gin.Context) {
	var input reviewInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	evidence := make([]domain.Evidence, 0, len(input.Evidence))
	for _, value := range input.Evidence {
		evidence = append(evidence, domain.Evidence{Kind: value.Kind, Title: value.Title, Reference: value.Reference, Excerpt: value.Excerpt, Reliability: value.Reliability, AttachmentID: value.AttachmentID})
	}
	annotation, opinion, err := h.reviews.RecordOpinion(c.Request.Context(), request, application.ReviewCommand{AnnotationID: domain.ID(c.Param("id")), Recommendation: input.Recommendation, CandidateIDs: input.CandidateIDs, Evidence: evidence, Comment: input.Comment, Expected: input.Version})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"annotation": annotation, "opinion": opinion})
}

func (h *Handler) OpenAdjudication(c *gin.Context) {
	request, _ := requestContext(c)
	adjudication, err := h.reviews.OpenAdjudication(c.Request.Context(), request, domain.ID(c.Param("id")))
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusCreated, adjudication)
}

type decisionInput struct {
	CandidateIDs []domain.ID    `json:"candidate_ids" validate:"required,min=1,max=30"`
	Rationale    string         `json:"rationale" validate:"required,max=10000"`
	Version      domain.Version `json:"version" validate:"required,min=1"`
}

func (h *Handler) DecideAdjudication(c *gin.Context) {
	var input decisionInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	decision, annotation, err := h.reviews.Decide(c.Request.Context(), request, domain.ID(c.Param("id")), input.CandidateIDs, input.Rationale, input.Version)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"adjudication": decision, "annotation": annotation})
}

func (h *Handler) CompareSnapshots(c *gin.Context) {
	request, _ := requestContext(c)
	from, to := domain.ID(c.Query("from")), domain.ID(c.Query("to"))
	if from == "" || to == "" {
		h.writeError(c, domain.NewValidationError("SNAPSHOT_IDS_REQUIRED", "比较快照需要 from 和 to", "query", "from 和 to 必填"))
		return
	}
	comparison, err := h.history.Compare(c.Request.Context(), request, from, to)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, comparison)
}
