package domain

import (
	"errors"
	"testing"
	"time"
)

func TestReplacingImageRequiresAnchorReconfirmation(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	glyph, err := NewGlyph("prj_oracle", "貞", "甲骨文", "武丁时期", "usr_author", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := glyph.AddImage(GlyphImage{StorageKey: "images/original.jpg", MediaType: "image/jpeg", Width: 1200, Height: 900, Checksum: "old-checksum", SourceID: "src_1"}, "usr_author", now); err != nil {
		t.Fatal(err)
	}
	imageID := glyph.Images[0].ID
	if err := glyph.AddAnchor(Anchor{ImageID: imageID, X: .2, Y: .1, Width: .3, Height: .4, Scale: 1.25}, "usr_author", now); err != nil {
		t.Fatal(err)
	}
	anchorID := glyph.Anchors[0].ID
	if glyph.Anchors[0].NeedsReview || glyph.Anchors[0].ConfirmedAt == nil {
		t.Fatal("new anchor should start confirmed")
	}

	replacedAt := now.Add(time.Hour)
	if err := glyph.ReplaceImage(imageID, GlyphImage{StorageKey: "images/replacement.jpg", MediaType: "image/jpeg", Width: 1600, Height: 1000, Checksum: "new-checksum"}, "usr_curator", replacedAt); err != nil {
		t.Fatal(err)
	}
	anchor := glyph.Anchors[0]
	if !anchor.NeedsReview || anchor.ConfirmedAt != nil || anchor.ConfirmedBy != nil {
		t.Fatalf("replacement did not invalidate confirmation: %+v", anchor)
	}
	if anchor.ImageRevision != 2 || glyph.Images[0].Revision != 2 {
		t.Fatalf("anchor and image revisions should advance together: anchor=%d image=%d", anchor.ImageRevision, glyph.Images[0].Revision)
	}
	if err := glyph.ConfirmAnchor(anchorID, 1, "usr_expert", replacedAt); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale image revision should conflict, got %v", err)
	}
	if err := glyph.ConfirmAnchor(anchorID, 2, "usr_expert", replacedAt); err != nil {
		t.Fatal(err)
	}
	if glyph.Anchors[0].NeedsReview || glyph.Anchors[0].ConfirmedBy == nil {
		t.Fatal("matching image revision should reconfirm anchor")
	}
}

func TestApprovedReadingsKeepParallelEvidence(t *testing.T) {
	now := time.Now().UTC()
	glyph, err := NewGlyph("prj_oracle", "貞", "甲骨文", "武丁时期", "usr_author", now)
	if err != nil {
		t.Fatal(err)
	}
	readings := []Reading{
		{ID: "rea_zhen", Text: "貞", Gloss: "占问", Approved: true, EvidenceIDs: []ID{"evi_parallel"}},
		{ID: "rea_ding", Text: "鼎", Gloss: "旧释", Approved: true, EvidenceIDs: []ID{"evi_counter"}},
	}
	for _, reading := range readings {
		if err := glyph.AddReading(reading, "usr_author", now); err != nil {
			t.Fatal(err)
		}
	}
	approved := glyph.ApprovedReadings()
	if len(approved) != 2 || approved[0].ID != "rea_ding" || approved[1].ID != "rea_zhen" {
		t.Fatalf("parallel readings were overwritten or ordered nondeterministically: %+v", approved)
	}
	approved[0].EvidenceIDs[0] = "mutated"
	if glyph.Readings[1].EvidenceIDs[0] != "evi_counter" {
		t.Fatal("returned readings must not alias aggregate state")
	}
}
