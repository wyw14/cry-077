package service

import (
	"context"
	"fmt"
	"time"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type ExportService struct {
	repository application.Repository
	files      application.FileStore
	encoder    application.ExportEncoder
	clock      application.Clock
}

func NewExportService(repository application.Repository, files application.FileStore, encoder application.ExportEncoder, clock application.Clock) *ExportService {
	return &ExportService{repository: repository, files: files, encoder: encoder, clock: clockOrSystem(clock)}
}

func (s *ExportService) Request(ctx context.Context, request application.RequestContext, command application.RequestExportCommand) (*domain.ExportRequest, error) {
	now := s.clock.Now()
	export, err := domain.NewExportRequest(command.ProjectID, request.Actor, command.Format, command.Fields, command.GlyphIDs, command.Purpose, command.IncludeRestricted, now)
	if err != nil {
		return nil, err
	}
	if err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		if err := tx.SaveExport(ctx, export); err != nil {
			return err
		}
		return appendAudit(ctx, tx, request, command.ProjectID, "export.requested", "export", export.ID, map[string]string{"purpose": export.Purpose}, now)
	}); err != nil {
		return nil, err
	}
	return export.Clone(), nil
}

func (s *ExportService) Process(ctx context.Context, requestID domain.ID) (*domain.ExportRequest, error) {
	if s.files == nil || s.encoder == nil {
		return nil, errorsNotConfigured("export adapters")
	}
	execution, err := application.NewExportExecution(ctx, requestID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	runCtx := execution.Context()
	export, err := s.repository.GetExport(runCtx, requestID)
	if err != nil {
		execution.Fail(err, s.clock.Now())
		return nil, err
	}
	if err := execution.Advance(application.ExportExecutionRunning, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := export.Start(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repository.SaveExport(runCtx, export); err != nil {
		return nil, err
	}
	glyphs := make([]*domain.Glyph, 0, len(export.GlyphIDs))
	for _, glyphID := range export.GlyphIDs {
		glyph, err := s.repository.GetGlyph(runCtx, glyphID)
		if err != nil {
			export.Fail("GLYPH_LOAD_FAILED")
			_ = s.repository.SaveExport(runCtx, export)
			execution.Fail(err, s.clock.Now())
			return nil, err
		}
		if glyph.ProjectID != export.ProjectID {
			export.Fail("PROJECT_SCOPE_MISMATCH")
			_ = s.repository.SaveExport(runCtx, export)
			execution.Fail(domain.ErrForbidden, s.clock.Now())
			return nil, domain.ErrForbidden
		}
		glyphs = append(glyphs, glyph)
	}
	if err := execution.Advance(application.ExportExecutionEncoding, s.clock.Now()); err != nil {
		return nil, err
	}
	reader, mediaType, err := s.encoder.Encode(runCtx, export, glyphs)
	if err != nil {
		export.Fail("ENCODE_FAILED")
		_ = s.repository.SaveExport(runCtx, export)
		execution.Fail(err, s.clock.Now())
		return nil, err
	}
	defer reader.Close()
	if err := execution.Advance(application.ExportExecutionStoring, s.clock.Now()); err != nil {
		return nil, err
	}
	meta, err := s.files.Put(runCtx, export.ProjectID, export.ID.String()+"."+string(export.Format), mediaType, reader, 32<<20)
	if err != nil {
		export.Fail("STORE_FAILED")
		_ = s.repository.SaveExport(runCtx, export)
		execution.Fail(err, s.clock.Now())
		return nil, err
	}
	if err := export.Complete(meta.Key, meta.Checksum, 7*24*time.Hour, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repository.SaveExport(runCtx, export); err != nil {
		return nil, err
	}
	if err := execution.Advance(application.ExportExecutionFinished, s.clock.Now()); err != nil {
		return nil, err
	}
	return export.Clone(), nil
}

func errorsNotConfigured(component string) error { return fmt.Errorf("%s not configured", component) }
