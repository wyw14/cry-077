package service

import (
	"context"
	"fmt"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type ReviewService struct {
	repository application.Repository
	notifier   application.Notifier
	clock      application.Clock
}

func NewReviewService(repository application.Repository, notifier application.Notifier, clock application.Clock) *ReviewService {
	return &ReviewService{repository: repository, notifier: notifier, clock: clockOrSystem(clock)}
}

func (s *ReviewService) RecordOpinion(ctx context.Context, request application.RequestContext, command application.ReviewCommand) (*domain.Annotation, domain.ReviewOpinion, error) {
	now := s.clock.Now()
	var updated *domain.Annotation
	var recorded domain.ReviewOpinion
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		annotation, err := tx.GetAnnotation(ctx, command.AnnotationID)
		if err != nil {
			return err
		}
		if !request.Actor.CanAccessProject(annotation.ProjectID) || !request.Actor.CanReview() {
			return domain.ErrForbidden
		}
		if annotation.Version != command.Expected {
			return &domain.ConflictError{Resource: "annotation", Expected: command.Expected, Actual: annotation.Version}
		}
		opinion, err := domain.NewReviewOpinion(annotation.ID, request.Actor, command.Recommendation, command.CandidateIDs, command.Evidence, command.Comment, now)
		if err != nil {
			return err
		}
		before := annotation.Version
		switch command.Recommendation {
		case domain.RecommendationApprove:
			if err := annotation.Approve(request.Actor, command.CandidateIDs, command.Expected, now); err != nil {
				return err
			}
		case domain.RecommendationReturn:
			if err := annotation.Return(request.Actor, command.Comment, command.Expected, now); err != nil {
				return err
			}
		case domain.RecommendationDispute:
			if len(command.Evidence) == 0 {
				return domain.NewValidationError("COUNTER_EVIDENCE_REQUIRED", "争议评议必须附反证", "evidence", "不能为空")
			}
			if err := annotation.Dispute(request.Actor, command.Evidence[0], command.Expected, now); err != nil {
				return err
			}
		}
		if err := tx.SaveOpinion(ctx, opinion); err != nil {
			return err
		}
		if err := tx.SaveAnnotation(ctx, annotation, before); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, annotation.ProjectID, "review.opinion_recorded", "annotation", annotation.ID, map[string]string{"recommendation": string(command.Recommendation)}, now); err != nil {
			return err
		}
		updated, recorded = annotation, opinion
		return nil
	})
	if err != nil {
		return nil, domain.ReviewOpinion{}, err
	}
	if s.notifier != nil {
		_ = s.notifier.Send(ctx, application.Notification{RecipientID: updated.AuthorID, Kind: "review_completed", Subject: "标注审核状态已更新", Body: string(updated.Status), ResourceID: updated.ID, CreatedAt: now})
	}
	return updated.Clone(), recorded, nil
}

func (s *ReviewService) OpenAdjudication(ctx context.Context, request application.RequestContext, annotationID domain.ID) (*domain.Adjudication, error) {
	now := s.clock.Now()
	var created *domain.Adjudication
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		annotation, err := tx.GetAnnotation(ctx, annotationID)
		if err != nil {
			return err
		}
		if annotation.Status != domain.AnnotationDisputed {
			return &domain.StateError{Entity: "annotation", From: string(annotation.Status), To: string(domain.AnnotationDisputed)}
		}
		if !request.Actor.CanAdjudicate() || !request.Actor.CanAccessProject(annotation.ProjectID) {
			return domain.ErrForbidden
		}
		opinions, err := tx.ListOpinions(ctx, annotation.ID)
		if err != nil {
			return err
		}
		ids := make([]domain.ID, 0, len(opinions))
		for _, opinion := range opinions {
			ids = append(ids, opinion.ID)
		}
		adjudication, err := domain.NewAdjudication(annotation.ID, ids, now)
		if err != nil {
			return err
		}
		if err := tx.SaveAdjudication(ctx, adjudication, 0); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, annotation.ProjectID, "adjudication.opened", "adjudication", adjudication.ID, nil, now); err != nil {
			return err
		}
		created = adjudication
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created.Clone(), nil
}

func (s *ReviewService) Decide(ctx context.Context, request application.RequestContext, adjudicationID domain.ID, accepted []domain.ID, rationale string, expected domain.Version) (*domain.Adjudication, *domain.Annotation, error) {
	now := s.clock.Now()
	var decision *domain.Adjudication
	var updated *domain.Annotation
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		adjudication, err := tx.GetAdjudication(ctx, adjudicationID)
		if err != nil {
			return err
		}
		annotation, err := tx.GetAnnotation(ctx, adjudication.AnnotationID)
		if err != nil {
			return err
		}
		if !request.Actor.CanAccessProject(annotation.ProjectID) {
			return domain.ErrForbidden
		}
		beforeDecision, beforeAnnotation := adjudication.Version, annotation.Version
		if err := adjudication.Decide(request.Actor, annotation, accepted, rationale, expected, now); err != nil {
			return err
		}
		if err := annotation.Approve(request.Actor, accepted, annotation.Version, now); err != nil {
			return fmt.Errorf("apply adjudication: %w", err)
		}
		if err := tx.SaveAdjudication(ctx, adjudication, beforeDecision); err != nil {
			return err
		}
		if err := tx.SaveAnnotation(ctx, annotation, beforeAnnotation); err != nil {
			return err
		}
		snapshot, err := domain.CaptureAnnotationSnapshot(annotation, request.Actor.ID, now)
		if err != nil {
			return err
		}
		if err := tx.SaveSnapshot(ctx, snapshot); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, annotation.ProjectID, "adjudication.decided", "adjudication", adjudication.ID, map[string]string{"preserved_viewpoints": fmt.Sprint(len(adjudication.PreservedCandidateIDs))}, now); err != nil {
			return err
		}
		decision, updated = adjudication, annotation
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return decision.Clone(), updated.Clone(), nil
}
