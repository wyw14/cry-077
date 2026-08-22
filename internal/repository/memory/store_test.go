package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

func newGlyph(t *testing.T, canonical string) *domain.Glyph {
	t.Helper()
	glyph, err := domain.NewGlyph("prj_oracle", canonical, "甲骨文", "武丁时期", "usr_author", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	return glyph
}

func TestWithinTxRollsBackEveryWriteOnError(t *testing.T) {
	store := New()
	glyph := newGlyph(t, "貞")
	errSentinel := errors.New("audit storage unavailable")
	err := store.WithinTx(context.Background(), func(tx application.TxRepository) error {
		if err := tx.SaveGlyph(context.Background(), glyph, 0); err != nil {
			return err
		}
		return errSentinel
	})
	if !errors.Is(err, errSentinel) {
		t.Fatalf("expected transaction error, got %v", err)
	}
	if _, err := store.GetGlyph(context.Background(), glyph.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rolled back glyph remained visible: %v", err)
	}
}

func TestWithinTxChecksCancellationBeforeCommit(t *testing.T) {
	store := New()
	glyph := newGlyph(t, "雨")
	ctx, cancel := context.WithCancel(context.Background())
	err := store.WithinTx(ctx, func(tx application.TxRepository) error {
		if err := tx.SaveGlyph(ctx, glyph, 0); err != nil {
			return err
		}
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if _, err := store.GetGlyph(context.Background(), glyph.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cancelled transaction committed: %v", err)
	}
}

func TestStoreUsesOptimisticVersionsAndDeepCopies(t *testing.T) {
	store := New()
	glyph := newGlyph(t, "翌")
	if err := store.SaveGlyph(context.Background(), glyph, 0); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.GetGlyph(context.Background(), glyph.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := loaded.AddSource(domain.SourceReference{Title: "铭图", Shelfmark: "0321", Copyright: "馆藏研究使用"}, "usr_author", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveGlyph(context.Background(), loaded, 99); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale version should conflict, got %v", err)
	}
	fresh, err := store.GetGlyph(context.Background(), glyph.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(fresh.Sources) != 0 {
		t.Fatal("failed save mutated stored aggregate")
	}
}
