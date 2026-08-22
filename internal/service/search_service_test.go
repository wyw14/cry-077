package service

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
	"github.com/wyw14/cry-077/internal/repository/memory"
)

func TestSearchDescendingIsStrictAndDeterministic(t *testing.T) {
	store := memory.New()
	for index, canonical := range []string{"雨", "貞", "翌"} {
		glyph, err := domain.NewGlyph("prj_oracle", canonical, "甲骨文", "武丁时期", "usr_author", time.Date(2026, 8, 22, 8, index, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		if err := store.SaveGlyph(context.Background(), glyph, 0); err != nil {
			t.Fatal(err)
		}
	}
	page, err := NewSearchService(store).Search(context.Background(), application.SearchGlyphsQuery{
		Actor: domain.Actor{ID: "usr_author", Role: domain.RoleResearcher, ProjectIDs: []domain.ID{"prj_oracle"}},
		Page:  domain.PageRequest{Page: 1, PageSize: 20, SortBy: "canonical", Direction: domain.SortDescending},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 3 || page.Items[0].Glyph.Canonical != "雨" || page.Items[2].Glyph.Canonical != "翌" {
		t.Fatalf("unexpected descending order: %+v", page.Items)
	}
}

func TestSearchAppliesReliabilityAndAnnotationStateFilters(t *testing.T) {
	store := memory.New()
	now := time.Now().UTC()
	high, _ := domain.NewGlyph("prj_oracle", "貞", "甲骨文", "武丁时期", "usr_author", now)
	low, _ := domain.NewGlyph("prj_oracle", "尞", "甲骨文", "帝乙时期", "usr_author", now)
	if err := high.AddSource(domain.SourceReference{Title: "合集", Reliability: domain.ReliabilityHigh, Copyright: "注明出处"}, "usr_author", now); err != nil {
		t.Fatal(err)
	}
	if err := low.AddSource(domain.SourceReference{Title: "残片", Reliability: domain.ReliabilityLow, Copyright: "注明出处"}, "usr_author", now); err != nil {
		t.Fatal(err)
	}
	for _, glyph := range []*domain.Glyph{high, low} {
		if err := store.SaveGlyph(context.Background(), glyph, 0); err != nil {
			t.Fatal(err)
		}
	}
	annotation, _ := domain.NewAnnotation("prj_oracle", high.ID, "usr_author", domain.AnnotationReading, now)
	if err := store.SaveAnnotation(context.Background(), annotation, 0); err != nil {
		t.Fatal(err)
	}
	page, err := NewSearchService(store).Search(context.Background(), application.SearchGlyphsQuery{
		Actor:  domain.Actor{ID: "usr_author", Role: domain.RoleResearcher, ProjectIDs: []domain.ID{"prj_oracle"}},
		Filter: domain.GlyphSearchFilter{Reliabilities: []domain.Reliability{domain.ReliabilityHigh}, AnnotationStates: []domain.AnnotationStatus{domain.AnnotationDraft}},
		Page:   domain.PageRequest{Page: 1, PageSize: 20, SortBy: "updated_at", Direction: domain.SortDescending},
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Items[0].Glyph.ID != high.ID {
		t.Fatalf("filters were not combined: %+v", page.Items)
	}
}
