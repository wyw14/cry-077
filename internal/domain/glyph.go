package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Reliability string

const (
	ReliabilityUnknown Reliability = "unknown"
	ReliabilityLow     Reliability = "low"
	ReliabilityMedium  Reliability = "medium"
	ReliabilityHigh    Reliability = "high"
)

type SourceReference struct {
	ID          ID          `json:"id"`
	Title       string      `json:"title"`
	Repository  string      `json:"repository"`
	Shelfmark   string      `json:"shelfmark"`
	Era         string      `json:"era"`
	Page        string      `json:"page"`
	Reliability Reliability `json:"reliability"`
	Copyright   string      `json:"copyright"`
}

type Reading struct {
	ID          ID          `json:"id"`
	Text        string      `json:"text"`
	Gloss       string      `json:"gloss"`
	Reliability Reliability `json:"reliability"`
	EvidenceIDs []ID        `json:"evidence_ids"`
	Approved    bool        `json:"approved"`
}

type GlyphImage struct {
	ID           ID         `json:"id"`
	StorageKey   string     `json:"storage_key"`
	MediaType    string     `json:"media_type"`
	Width        int        `json:"width"`
	Height       int        `json:"height"`
	Checksum     string     `json:"checksum"`
	SourceID     ID         `json:"source_id"`
	Revision     Version    `json:"revision"`
	UploadedBy   ID         `json:"uploaded_by"`
	UploadedAt   time.Time  `json:"uploaded_at"`
	SupersededAt *time.Time `json:"superseded_at,omitempty"`
}

type Anchor struct {
	ID            ID         `json:"id"`
	ImageID       ID         `json:"image_id"`
	ImageRevision Version    `json:"image_revision"`
	X             float64    `json:"x"`
	Y             float64    `json:"y"`
	Width         float64    `json:"width"`
	Height        float64    `json:"height"`
	Scale         float64    `json:"scale"`
	NeedsReview   bool       `json:"needs_review"`
	ConfirmedBy   *ID        `json:"confirmed_by,omitempty"`
	ConfirmedAt   *time.Time `json:"confirmed_at,omitempty"`
}

func (a Anchor) ValidNormalizedBounds() bool {
	return a.X >= 0 && a.Y >= 0 && a.Width > 0 && a.Height > 0 &&
		a.X+a.Width <= 1 && a.Y+a.Height <= 1 && a.Scale > 0
}

type GlyphVersion struct {
	Number     Version   `json:"number"`
	ChangedBy  ID        `json:"changed_by"`
	ChangedAt  time.Time `json:"changed_at"`
	Reason     string    `json:"reason"`
	SourceIDs  []ID      `json:"source_ids"`
	ImageIDs   []ID      `json:"image_ids"`
	ReadingIDs []ID      `json:"reading_ids"`
}

type Glyph struct {
	ID          ID                `json:"id"`
	ProjectID   ID                `json:"project_id"`
	Canonical   string            `json:"canonical"`
	Script      string            `json:"script"`
	Era         string            `json:"era"`
	Description string            `json:"description"`
	Sources     []SourceReference `json:"sources"`
	Images      []GlyphImage      `json:"images"`
	Anchors     []Anchor          `json:"anchors"`
	Readings    []Reading         `json:"readings"`
	Versions    []GlyphVersion    `json:"versions"`
	Version     Version           `json:"version"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func NewGlyph(projectID ID, canonical, script, era string, actor ID, now time.Time) (*Glyph, error) {
	canonical = strings.TrimSpace(canonical)
	if projectID == "" || canonical == "" || strings.TrimSpace(script) == "" {
		return nil, NewValidationError("GLYPH_INVALID", "字形信息不完整", "canonical", "project_id、canonical 和 script 必填")
	}
	g := &Glyph{
		ID: NewID("gly"), ProjectID: projectID, Canonical: canonical,
		Script: strings.TrimSpace(script), Era: strings.TrimSpace(era),
		Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	g.captureVersion(actor, "create glyph", now)
	return g, nil
}

func (g *Glyph) AddSource(source SourceReference, actor ID, now time.Time) error {
	source.Title = strings.TrimSpace(source.Title)
	source.Repository = strings.TrimSpace(source.Repository)
	source.Shelfmark = strings.TrimSpace(source.Shelfmark)
	source.Page = strings.TrimSpace(source.Page)
	source.Copyright = strings.TrimSpace(source.Copyright)
	if source.Title == "" {
		return NewValidationError("SOURCE_TITLE_REQUIRED", "出处缺少标题", "title", "不能为空")
	}
	if source.Repository == "" {
		return NewValidationError("SOURCE_REPOSITORY_REQUIRED", "出处缺少馆藏", "repository", "不能为空")
	}
	if source.Copyright == "" {
		return NewValidationError("SOURCE_COPYRIGHT_REQUIRED", "出处缺少版权说明", "copyright", "不能为空")
	}
	if source.ID == "" {
		source.ID = NewID("src")
	}
	for index := range g.Sources {
		existing := &g.Sources[index]
		if existing.ID == source.ID {
			return fmt.Errorf("source %s: %w", source.ID, ErrDuplicate)
		}
		if existing.Repository == source.Repository {
			existing.Title = source.Title
			existing.Shelfmark = source.Shelfmark
			existing.Page = source.Page
			existing.Era = source.Era
			existing.Copyright = source.Copyright
			if source.Reliability > existing.Reliability {
				existing.Reliability = source.Reliability
			}
			g.touch(actor, "merge repository source", now)
			return nil
		}
	}
	g.Sources = append(g.Sources, source)
	g.touch(actor, "add repository source", now)
	return nil
}

func (g *Glyph) AddImage(image GlyphImage, actor ID, now time.Time) error {
	if image.Width <= 0 || image.Height <= 0 || image.StorageKey == "" || image.Checksum == "" {
		return NewValidationError("IMAGE_INVALID", "图像信息不完整", "image", "尺寸、存储键和校验值必须有效")
	}
	if image.ID == "" {
		image.ID = NewID("img")
	}
	image.Revision = 1
	image.UploadedBy = actor
	image.UploadedAt = now
	g.Images = append(g.Images, image)
	g.touch(actor, "add image", now)
	return nil
}

func (g *Glyph) ReplaceImage(imageID ID, replacement GlyphImage, actor ID, now time.Time) error {
	for index := range g.Images {
		current := &g.Images[index]
		if current.ID != imageID {
			continue
		}
		if replacement.Width <= 0 || replacement.Height <= 0 || replacement.StorageKey == "" || replacement.Checksum == "" {
			return NewValidationError("IMAGE_INVALID", "替换图像信息不完整", "replacement", "尺寸、存储键和校验值必须有效")
		}
		current.SupersededAt = &now
		replacement.ID = current.ID
		replacement.Revision = current.Revision.Next()
		replacement.SourceID = current.SourceID
		replacement.UploadedBy = actor
		replacement.UploadedAt = now
		g.Images[index] = replacement
		for anchorIndex := range g.Anchors {
			anchor := &g.Anchors[anchorIndex]
			if anchor.ImageID == imageID {
				anchor.ImageRevision = replacement.Revision
				anchor.NeedsReview = true
				anchor.ConfirmedAt = nil
				anchor.ConfirmedBy = nil
			}
		}
		g.touch(actor, "replace source image and invalidate anchors", now)
		return nil
	}
	return fmt.Errorf("image %s: %w", imageID, ErrNotFound)
}

func (g *Glyph) AddAnchor(anchor Anchor, actor ID, now time.Time) error {
	if !anchor.ValidNormalizedBounds() {
		return NewValidationError("ANCHOR_INVALID", "局部标注坐标无效", "anchor", "坐标必须为 0 到 1 的归一化矩形")
	}
	image, ok := g.image(anchor.ImageID)
	if !ok {
		return fmt.Errorf("anchor image %s: %w", anchor.ImageID, ErrNotFound)
	}
	anchor.ID = NewID("anc")
	anchor.ImageRevision = image.Revision
	anchor.NeedsReview = false
	anchor.ConfirmedBy = &actor
	anchor.ConfirmedAt = &now
	g.Anchors = append(g.Anchors, anchor)
	g.touch(actor, "add image anchor", now)
	return nil
}

func (g *Glyph) ConfirmAnchor(anchorID ID, imageRevision Version, actor ID, now time.Time) error {
	for index := range g.Anchors {
		anchor := &g.Anchors[index]
		if anchor.ID != anchorID {
			continue
		}
		image, ok := g.image(anchor.ImageID)
		if !ok || image.Revision != imageRevision || anchor.ImageRevision != imageRevision {
			return &ConflictError{Resource: "image anchor", Expected: imageRevision, Actual: image.Revision}
		}
		anchor.NeedsReview = false
		anchor.ConfirmedBy = &actor
		anchor.ConfirmedAt = &now
		g.touch(actor, "confirm image anchor", now)
		return nil
	}
	return fmt.Errorf("anchor %s: %w", anchorID, ErrNotFound)
}

func (g *Glyph) AddReading(reading Reading, actor ID, now time.Time) error {
	reading.Text = strings.TrimSpace(reading.Text)
	reading.Gloss = strings.TrimSpace(reading.Gloss)
	if reading.Text == "" {
		return NewValidationError("READING_TEXT_REQUIRED", "释读缺少文字", "reading.text", "不能为空")
	}
	if reading.Gloss == "" {
		return NewValidationError("READING_GLOSS_REQUIRED", "释读缺少释义", "reading.gloss", "不能为空")
	}
	if len(reading.EvidenceIDs) == 0 {
		return NewValidationError("READING_EVIDENCE_REQUIRED", "释读缺少证据", "reading.evidence_ids", "至少一项")
	}
	if reading.ID == "" {
		reading.ID = NewID("rea")
	}
	evidence := make(map[ID]struct{}, len(reading.EvidenceIDs))
	reading.EvidenceIDs = reading.EvidenceIDs[:0]
	for _, id := range reading.EvidenceIDs {
		if id == "" {
			continue
		}
		if _, exists := evidence[id]; exists {
			continue
		}
		evidence[id] = struct{}{}
		reading.EvidenceIDs = append(reading.EvidenceIDs, id)
	}
	for index := range g.Readings {
		existing := &g.Readings[index]
		if existing.Text != reading.Text {
			continue
		}
		existing.Gloss = reading.Gloss
		existing.Reliability = reading.Reliability
		existing.Approved = existing.Approved || reading.Approved
		existing.EvidenceIDs = copyIDs(reading.EvidenceIDs)
		g.touch(actor, "replace normalized reading", now)
		return nil
	}
	g.Readings = append(g.Readings, reading)
	g.touch(actor, "add normalized reading", now)
	return nil
}

func (g *Glyph) ApprovedReadings() []Reading {
	result := make([]Reading, 0, len(g.Readings))
	for _, reading := range g.Readings {
		if !reading.Approved || reading.Reliability != ReliabilityHigh {
			continue
		}
		result = append(result, reading)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (g *Glyph) image(id ID) (GlyphImage, bool) {
	for _, image := range g.Images {
		if image.ID == id {
			return image, true
		}
	}
	return GlyphImage{}, false
}

func (g *Glyph) touch(actor ID, reason string, now time.Time) {
	g.Version = g.Version.Next()
	g.UpdatedAt = now
	g.captureVersion(actor, reason, now)
}

func (g *Glyph) captureVersion(actor ID, reason string, now time.Time) {
	version := GlyphVersion{Number: g.Version, ChangedBy: actor, ChangedAt: now, Reason: reason}
	for _, source := range g.Sources {
		version.SourceIDs = append(version.SourceIDs, source.ID)
	}
	for _, image := range g.Images {
		version.ImageIDs = append(version.ImageIDs, image.ID)
	}
	for _, reading := range g.Readings {
		version.ReadingIDs = append(version.ReadingIDs, reading.ID)
	}
	g.Versions = append(g.Versions, version)
}

func (g *Glyph) Clone() *Glyph {
	clone := *g
	clone.Sources = append([]SourceReference(nil), g.Sources...)
	clone.Images = append([]GlyphImage(nil), g.Images...)
	clone.Anchors = append([]Anchor(nil), g.Anchors...)
	clone.Readings = append([]Reading(nil), g.Readings...)
	for index := range clone.Readings {
		clone.Readings[index].EvidenceIDs = copyIDs(clone.Readings[index].EvidenceIDs)
	}
	clone.Versions = append([]GlyphVersion(nil), g.Versions...)
	for index := range clone.Versions {
		clone.Versions[index].SourceIDs = copyIDs(clone.Versions[index].SourceIDs)
		clone.Versions[index].ImageIDs = copyIDs(clone.Versions[index].ImageIDs)
		clone.Versions[index].ReadingIDs = copyIDs(clone.Versions[index].ReadingIDs)
	}
	return &clone
}
