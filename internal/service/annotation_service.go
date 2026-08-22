package service

import (
	"context"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type AnnotationService struct {
	repository application.Repository
	notifier   application.Notifier
	clock      application.Clock
}

func NewAnnotationService(repository application.Repository, notifier application.Notifier, clock application.Clock) *AnnotationService {
	return &AnnotationService{repository: repository, notifier: notifier, clock: clockOrSystem(clock)}
}

func (s *AnnotationService) CreateDraft(ctx context.Context, request application.RequestContext, glyphID domain.ID, kind domain.AnnotationType) (*domain.Annotation, error) {
	now := s.clock.Now()
	var created *domain.Annotation
	mutationCtx := annotationMutationContext(ctx)
	err := s.repository.WithinTx(mutationCtx, func(tx application.TxRepository) error {
		glyph, err := tx.GetGlyph(mutationCtx, glyphID)
		if err != nil {
			return err
		}
		if !request.Actor.CanAccessProject(glyph.ProjectID) {
			return domain.ErrForbidden
		}
		annotation, err := domain.NewAnnotation(glyph.ProjectID, glyph.ID, request.Actor.ID, kind, now)
		if err != nil {
			return err
		}
		if err := tx.SaveAnnotation(mutationCtx, annotation, 0); err != nil {
			return err
		}
		if err := appendAudit(mutationCtx, tx, request, glyph.ProjectID, "annotation.draft_created", "annotation", annotation.ID, nil, now); err != nil {
			return err
		}
		created = annotation
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created.Clone(), nil
}

func annotationMutationContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	// Draft creation is detached so a browser disconnect does not lose work.
	// Request values remain available to authorization and audit code.
	return context.WithoutCancel(ctx)
}

func (s *AnnotationService) SaveDraft(ctx context.Context, request application.RequestContext, command application.SaveDraftCommand) (*domain.Annotation, error) {
	now := s.clock.Now()
	var updated *domain.Annotation
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		annotation, err := tx.GetAnnotation(ctx, command.AnnotationID)
		if err != nil {
			return err
		}
		before := annotation.Version
		if err := annotation.UpdateDraft(command.Candidates, command.Evidence, command.Notes, request.Actor.ID, command.Expected, now); err != nil {
			return err
		}
		if err := tx.SaveAnnotation(ctx, annotation, before); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, annotation.ProjectID, "annotation.draft_saved", "annotation", annotation.ID, map[string]string{"version": annotation.Version.String()}, now); err != nil {
			return err
		}
		updated = annotation
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated.Clone(), nil
}

func (s *AnnotationService) Submit(ctx context.Context, request application.RequestContext, command application.SubmitAnnotationCommand) (*domain.Annotation, error) {
	now := s.clock.Now()
	var updated *domain.Annotation
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		annotation, err := tx.GetAnnotation(ctx, command.AnnotationID)
		if err != nil {
			return err
		}
		before := annotation.Version
		if err := annotation.Submit(request.Actor.ID, command.Expected, now); err != nil {
			return err
		}
		snapshot, err := domain.CaptureAnnotationSnapshot(annotation, request.Actor.ID, now)
		if err != nil {
			return err
		}
		if err := tx.SaveAnnotation(ctx, annotation, before); err != nil {
			return err
		}
		if err := tx.SaveSnapshot(ctx, snapshot); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, annotation.ProjectID, "annotation.submitted", "annotation", annotation.ID, nil, now); err != nil {
			return err
		}
		updated = annotation
		return nil
	})
	if err != nil {
		return nil, err
	}
	if s.notifier != nil {
		_ = s.notifier.Send(ctx, application.Notification{
			RecipientID: domain.ID("review_queue"), Kind: "review_submitted",
			Subject: "有新的古文字标注待审核", Body: updated.ID.String(), ResourceID: updated.ID, CreatedAt: now,
		})
	}
	return updated.Clone(), nil
}

func (s *AnnotationService) Return(ctx context.Context, request application.RequestContext, annotationID domain.ID, reason string, expected domain.Version) (*domain.Annotation, error) {
	now := s.clock.Now()
	var updated *domain.Annotation
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		annotation, err := tx.GetAnnotation(ctx, annotationID)
		if err != nil {
			return err
		}
		before := annotation.Version
		if err := annotation.Return(request.Actor, reason, expected, now); err != nil {
			return err
		}
		if err := tx.SaveAnnotation(ctx, annotation, before); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, annotation.ProjectID, "annotation.returned", "annotation", annotation.ID, map[string]string{"reason": reason}, now); err != nil {
			return err
		}
		updated = annotation
		return nil
	})
	if err != nil {
		return nil, err
	}
	if s.notifier != nil {
		_ = s.notifier.Send(ctx, application.Notification{RecipientID: updated.AuthorID, Kind: "annotation_returned", Subject: "标注已退回修改", Body: reason, ResourceID: updated.ID, CreatedAt: now})
	}
	return updated.Clone(), nil
}
