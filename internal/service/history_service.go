package service

import (
	"context"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type HistoryService struct {
	repository application.Repository
	clock      application.Clock
}

func NewHistoryService(repository application.Repository, clock application.Clock) *HistoryService {
	return &HistoryService{repository: repository, clock: clockOrSystem(clock)}
}

func (s *HistoryService) Capture(ctx context.Context, request application.RequestContext, annotationID domain.ID) (*domain.AnnotationSnapshot, error) {
	var created *domain.AnnotationSnapshot
	now := s.clock.Now()
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		annotation, err := tx.GetAnnotation(ctx, annotationID)
		if err != nil {
			return err
		}
		if !request.Actor.CanAccessProject(annotation.ProjectID) {
			return domain.ErrForbidden
		}
		snapshot, err := domain.CaptureAnnotationSnapshot(annotation, request.Actor.ID, now)
		if err != nil {
			return err
		}
		if err := tx.SaveSnapshot(ctx, snapshot); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, annotation.ProjectID, "annotation.snapshot_created", "annotation_snapshot", snapshot.ID, nil, now); err != nil {
			return err
		}
		created = snapshot
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created.Clone(), nil
}

func (s *HistoryService) Compare(ctx context.Context, request application.RequestContext, fromID, toID domain.ID) (domain.SnapshotComparison, error) {
	from, err := s.repository.GetSnapshot(ctx, fromID)
	if err != nil {
		return domain.SnapshotComparison{}, err
	}
	to, err := s.repository.GetSnapshot(ctx, toID)
	if err != nil {
		return domain.SnapshotComparison{}, err
	}
	annotation, err := s.repository.GetAnnotation(ctx, from.AnnotationID)
	if err != nil {
		return domain.SnapshotComparison{}, err
	}
	if !request.Actor.CanAccessProject(annotation.ProjectID) {
		return domain.SnapshotComparison{}, domain.ErrForbidden
	}
	return domain.CompareSnapshots(from, to)
}
