package service

import (
	"context"
	"fmt"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type GlyphService struct {
	repository application.Repository
	indexer    application.SearchIndexer
	clock      application.Clock
}

func NewGlyphService(repository application.Repository, indexer application.SearchIndexer, clock application.Clock) *GlyphService {
	return &GlyphService{repository: repository, indexer: indexer, clock: clockOrSystem(clock)}
}

func (s *GlyphService) Create(ctx context.Context, request application.RequestContext, command application.CreateGlyphCommand) (*domain.Glyph, error) {
	if !request.Actor.CanAccessProject(command.ProjectID) {
		return nil, domain.ErrForbidden
	}
	now := s.clock.Now()
	glyph, err := domain.NewGlyph(command.ProjectID, command.Canonical, command.Script, command.Era, request.Actor.ID, now)
	if err != nil {
		return nil, err
	}
	glyph.Description = command.Description
	for _, source := range command.Sources {
		if err := glyph.AddSource(source, request.Actor.ID, now); err != nil {
			return nil, err
		}
	}
	if err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		if err := tx.SaveGlyph(ctx, glyph, 0); err != nil {
			return err
		}
		return appendAudit(ctx, tx, request, command.ProjectID, "glyph.created", "glyph", glyph.ID, map[string]string{"canonical": glyph.Canonical}, now)
	}); err != nil {
		return nil, err
	}
	if s.indexer != nil {
		if err := s.indexer.IndexGlyph(ctx, glyph); err != nil {
			return nil, fmt.Errorf("index glyph: %w", err)
		}
	}
	return glyph.Clone(), nil
}

func (s *GlyphService) ReplaceImage(ctx context.Context, request application.RequestContext, command application.ReplaceImageCommand) (*domain.Glyph, error) {
	now := s.clock.Now()
	var updated *domain.Glyph
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		glyph, err := tx.GetGlyph(ctx, command.GlyphID)
		if err != nil {
			return err
		}
		if !request.Actor.CanAccessProject(glyph.ProjectID) {
			return domain.ErrForbidden
		}
		if glyph.Version != command.Expected {
			return &domain.ConflictError{Resource: "glyph", Expected: command.Expected, Actual: glyph.Version}
		}
		before := glyph.Version
		replacement := domain.GlyphImage{
			StorageKey: command.StorageKey, MediaType: command.MediaType, Width: command.Width,
			Height: command.Height, Checksum: command.Checksum,
		}
		if err := glyph.ReplaceImage(command.ImageID, replacement, request.Actor.ID, now); err != nil {
			return err
		}
		if err := tx.SaveGlyph(ctx, glyph, before); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, glyph.ProjectID, "glyph.image_replaced", "glyph", glyph.ID, map[string]string{"image_id": command.ImageID.String()}, now); err != nil {
			return err
		}
		updated = glyph
		return nil
	})
	if err != nil {
		return nil, err
	}
	if s.indexer != nil {
		if err := s.indexer.IndexGlyph(ctx, updated); err != nil {
			return nil, fmt.Errorf("reindex glyph: %w", err)
		}
	}
	return updated.Clone(), nil
}

func (s *GlyphService) AddAnchor(ctx context.Context, request application.RequestContext, glyphID domain.ID, anchor domain.Anchor, expected domain.Version) (*domain.Glyph, error) {
	now := s.clock.Now()
	var updated *domain.Glyph
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		glyph, err := tx.GetGlyph(ctx, glyphID)
		if err != nil {
			return err
		}
		if !request.Actor.CanAccessProject(glyph.ProjectID) {
			return domain.ErrForbidden
		}
		if glyph.Version != expected {
			return &domain.ConflictError{Resource: "glyph", Expected: expected, Actual: glyph.Version}
		}
		before := glyph.Version
		if err := glyph.AddAnchor(anchor, request.Actor.ID, now); err != nil {
			return err
		}
		if err := tx.SaveGlyph(ctx, glyph, before); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, glyph.ProjectID, "glyph.anchor_added", "glyph", glyph.ID, nil, now); err != nil {
			return err
		}
		updated = glyph
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated.Clone(), nil
}

func (s *GlyphService) ConfirmAnchor(ctx context.Context, request application.RequestContext, glyphID, anchorID domain.ID, imageRevision, expected domain.Version) (*domain.Glyph, error) {
	now := s.clock.Now()
	var updated *domain.Glyph
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		glyph, err := tx.GetGlyph(ctx, glyphID)
		if err != nil {
			return err
		}
		if !request.Actor.CanAccessProject(glyph.ProjectID) {
			return domain.ErrForbidden
		}
		if glyph.Version != expected {
			return &domain.ConflictError{Resource: "glyph", Expected: expected, Actual: glyph.Version}
		}
		before := glyph.Version
		if err := glyph.ConfirmAnchor(anchorID, imageRevision, request.Actor.ID, now); err != nil {
			return err
		}
		if err := tx.SaveGlyph(ctx, glyph, before); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, glyph.ProjectID, "glyph.anchor_confirmed", "anchor", anchorID, nil, now); err != nil {
			return err
		}
		updated = glyph
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated.Clone(), nil
}
