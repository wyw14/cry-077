package platform

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/wyw14/cry-077/internal/domain"
)

func TestLocalFileStoreValidatesTypeSizeAndPath(t *testing.T) {
	store, err := NewLocalFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Put(context.Background(), "prj_oracle", "payload.exe", "application/octet-stream", strings.NewReader("x"), 10); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("unexpected media type result: %v", err)
	}
	if _, err := store.Put(context.Background(), "prj_oracle", "large.txt", "text/plain", strings.NewReader("too large"), 3); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("oversized file should fail: %v", err)
	}
	meta, err := store.Put(context.Background(), "prj_oracle", "../evidence.txt", "text/plain", strings.NewReader("同版辞例"), 1024)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(meta.Key, "..") || !strings.HasSuffix(meta.Key, "evidence.txt") {
		t.Fatalf("unsafe storage key: %q", meta.Key)
	}
	if _, _, err := store.Open(context.Background(), "../outside.txt"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("path traversal should be forbidden: %v", err)
	}
}

func TestExportEncoderIncludesOnlyRequestedFields(t *testing.T) {
	glyph, err := domain.NewGlyph("prj_oracle", "貞", "甲骨文", "武丁时期", "usr_author", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	glyph.Description = "internal description must not be exported"
	if err := glyph.AddSource(domain.SourceReference{Title: "合集", Shelfmark: "6057 正", Copyright: "研究引用需注明出处"}, "usr_author", time.Now()); err != nil {
		t.Fatal(err)
	}
	request := &domain.ExportRequest{Format: domain.ExportCSV, Fields: []string{"canonical", "source_shelfmark", "copyright"}}
	reader, mediaType, err := (LocalExportEncoder{}).Encode(context.Background(), request, []*domain.Glyph{glyph})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	rows, err := csv.NewReader(reader).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if mediaType != "text/csv" || len(rows) != 2 || len(rows[0]) != 3 || rows[1][1] != "6057 正" {
		t.Fatalf("unexpected controlled export: media=%s rows=%v", mediaType, rows)
	}
	data, _ := io.ReadAll(strings.NewReader(strings.Join(rows[1], ",")))
	if strings.Contains(string(data), glyph.Description) {
		t.Fatal("unrequested description leaked into export")
	}
}

func TestExportRequestRejectsUnlistedAndRestrictedFields(t *testing.T) {
	actor := domain.Actor{ID: "usr_author", Role: domain.RoleResearcher, ProjectIDs: []domain.ID{"prj_oracle"}}
	if _, err := domain.NewExportRequest("prj_oracle", actor, domain.ExportCSV, []string{"canonical", "private_note"}, []domain.ID{"gly_1"}, "阶段复核", false, time.Now()); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("unlisted field should fail: %v", err)
	}
	if _, err := domain.NewExportRequest("prj_oracle", actor, domain.ExportCSV, []string{"canonical"}, []domain.ID{"gly_1"}, "阶段复核", true, time.Now()); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("restricted export should require curator: %v", err)
	}
}
