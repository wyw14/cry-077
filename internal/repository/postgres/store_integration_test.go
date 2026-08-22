package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

func TestPostgresRepositoryPersistsAggregatesAndRollsBack(t *testing.T) {
	databaseURL := os.Getenv("CRY077_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("CRY077_TEST_DATABASE_URL is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	store, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.MigrateFile(ctx, filepath.Join("..", "..", "..", "migrations", "0001_init.sql")); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	project, err := domain.NewResearchProject("仓储集成测试 "+domain.NewID("run").String(), "事务与 JSONB 往返", "usr_owner", domain.VisibilityPrivate, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProject(ctx, project, 0); err != nil {
		t.Fatal(err)
	}
	glyph, err := domain.NewGlyph(project.ID, "貞", "甲骨文", "武丁时期", "usr_owner", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := glyph.AddSource(domain.SourceReference{Title: "合集", Shelfmark: "6057 正", Reliability: domain.ReliabilityHigh, Copyright: "注明出处"}, "usr_owner", now); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveGlyph(ctx, glyph, 0); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.GetGlyph(ctx, glyph.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Canonical != glyph.Canonical || len(loaded.Sources) != 1 || loaded.Sources[0].Shelfmark != "6057 正" {
		t.Fatalf("JSONB aggregate did not round trip: %+v", loaded)
	}

	annotation, err := domain.NewAnnotation(project.ID, glyph.ID, "usr_owner", domain.AnnotationReading, now)
	if err != nil {
		t.Fatal(err)
	}
	rollback := errors.New("force rollback")
	err = store.WithinTx(ctx, func(tx application.TxRepository) error {
		if err := tx.SaveAnnotation(ctx, annotation, 0); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("expected rollback marker, got %v", err)
	}
	if _, err := store.GetAnnotation(ctx, annotation.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rolled back annotation is visible: %v", err)
	}
}
