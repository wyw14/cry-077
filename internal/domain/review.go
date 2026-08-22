package domain

import (
	"fmt"
	"strings"
	"time"
)

type ReviewRecommendation string

const (
	RecommendationApprove ReviewRecommendation = "approve"
	RecommendationReturn  ReviewRecommendation = "return"
	RecommendationDispute ReviewRecommendation = "dispute"
)

type ReviewOpinion struct {
	ID             ID                   `json:"id"`
	AnnotationID   ID                   `json:"annotation_id"`
	ReviewerID     ID                   `json:"reviewer_id"`
	Recommendation ReviewRecommendation `json:"recommendation"`
	CandidateIDs   []ID                 `json:"candidate_ids"`
	Evidence       []Evidence           `json:"evidence"`
	Comment        string               `json:"comment"`
	CreatedAt      time.Time            `json:"created_at"`
}

func NewReviewOpinion(annotationID ID, reviewer Actor, recommendation ReviewRecommendation, candidateIDs []ID, evidence []Evidence, comment string, now time.Time) (ReviewOpinion, error) {
	if !reviewer.CanReview() {
		return ReviewOpinion{}, ErrForbidden
	}
	switch recommendation {
	case RecommendationApprove, RecommendationReturn, RecommendationDispute:
	default:
		return ReviewOpinion{}, NewValidationError("RECOMMENDATION_INVALID", "评议建议无效", "recommendation", string(recommendation))
	}
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return ReviewOpinion{}, NewValidationError("REVIEW_COMMENT_REQUIRED", "评议必须说明依据", "comment", "不能为空")
	}
	if recommendation == RecommendationApprove && len(candidateIDs) == 0 {
		return ReviewOpinion{}, NewValidationError("REVIEW_CANDIDATE_REQUIRED", "通过建议必须指明观点", "candidate_ids", "不能为空")
	}
	return ReviewOpinion{
		ID: NewID("opi"), AnnotationID: annotationID, ReviewerID: reviewer.ID,
		Recommendation: recommendation, CandidateIDs: copyIDs(candidateIDs),
		Evidence: append([]Evidence(nil), evidence...), Comment: comment, CreatedAt: now,
	}, nil
}

type AdjudicationStatus string

const (
	AdjudicationOpen    AdjudicationStatus = "open"
	AdjudicationDecided AdjudicationStatus = "decided"
	AdjudicationRevoked AdjudicationStatus = "revoked"
)

type Adjudication struct {
	ID                    ID                 `json:"id"`
	AnnotationID          ID                 `json:"annotation_id"`
	Status                AdjudicationStatus `json:"status"`
	OpinionIDs            []ID               `json:"opinion_ids"`
	AcceptedCandidateIDs  []ID               `json:"accepted_candidate_ids"`
	PreservedCandidateIDs []ID               `json:"preserved_candidate_ids"`
	Rationale             string             `json:"rationale"`
	DecidedBy             *ID                `json:"decided_by,omitempty"`
	CreatedAt             time.Time          `json:"created_at"`
	DecidedAt             *time.Time         `json:"decided_at,omitempty"`
	Version               Version            `json:"version"`
}

func NewAdjudication(annotationID ID, opinionIDs []ID, now time.Time) (*Adjudication, error) {
	if annotationID == "" || len(opinionIDs) < 2 {
		return nil, NewValidationError("ADJUDICATION_INVALID", "争议裁决至少需要两份评议", "opinion_ids", "至少两项")
	}
	return &Adjudication{
		ID: NewID("adj"), AnnotationID: annotationID, Status: AdjudicationOpen,
		OpinionIDs: copyIDs(opinionIDs), CreatedAt: now, Version: 1,
	}, nil
}

func (a *Adjudication) Decide(actor Actor, annotation *Annotation, accepted []ID, rationale string, expected Version, now time.Time) error {
	if !actor.CanAdjudicate() {
		return ErrForbidden
	}
	if a.Status != AdjudicationOpen {
		return &StateError{Entity: "adjudication", From: string(a.Status), To: string(AdjudicationDecided)}
	}
	if a.Version != expected {
		return &ConflictError{Resource: "adjudication", Expected: expected, Actual: a.Version}
	}
	if annotation == nil || annotation.ID != a.AnnotationID {
		return fmt.Errorf("annotation: %w", ErrNotFound)
	}
	if len(accepted) == 0 || strings.TrimSpace(rationale) == "" {
		return NewValidationError("ADJUDICATION_DECISION_INVALID", "裁决缺少结论或理由", "decision", "accepted_candidate_ids 和 rationale 必填")
	}
	known := make(map[ID]struct{}, len(annotation.Candidates))
	for _, candidate := range annotation.Candidates {
		known[candidate.ID] = struct{}{}
		a.PreservedCandidateIDs = append(a.PreservedCandidateIDs, candidate.ID)
	}
	for _, candidateID := range accepted {
		if _, ok := known[candidateID]; !ok {
			return fmt.Errorf("candidate %s: %w", candidateID, ErrNotFound)
		}
	}
	a.AcceptedCandidateIDs = copyIDs(accepted)
	a.Rationale = strings.TrimSpace(rationale)
	a.Status = AdjudicationDecided
	a.DecidedBy = &actor.ID
	a.DecidedAt = &now
	a.Version = a.Version.Next()
	return nil
}

func (a *Adjudication) Clone() *Adjudication {
	clone := *a
	clone.OpinionIDs = copyIDs(a.OpinionIDs)
	clone.AcceptedCandidateIDs = copyIDs(a.AcceptedCandidateIDs)
	clone.PreservedCandidateIDs = copyIDs(a.PreservedCandidateIDs)
	return &clone
}
