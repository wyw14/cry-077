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
	if strings.TrimSpace(source.Title) == "" || strings.TrimSpace(source.Copyright) == "" {
		return NewValidationError("SOURCE_INVALID", "出处信息不完整", "title", "title 和 copyright 必填")
	}
	if source.ID == "" {
		source.ID = NewID("src")
	}
	for _, existing := range g.Sources {
		if existing.ID == source.ID || (existing.Repository == source.Repository && existing.Shelfmark == source.Shelfmark && existing.Page == source.Page) {
			return fmt.Errorf("source %s: %w", source.ID, ErrDuplicate)
		}
	}
	g.Sources = append(g.Sources, source)
	g.touch(actor, "add source", now)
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
	if replacement.Width <= 0 || replacement.Height <= 0 {
		return NewValidationError("IMAGE_INVALID", "替换图像尺寸无效", "replacement", "width 和 height 必须为正数")
	}
	if strings.TrimSpace(replacement.StorageKey) == "" {
		return NewValidationError("IMAGE_INVALID", "替换图像缺少存储键", "replacement.storage_key", "不能为空")
	}
	if strings.TrimSpace(replacement.Checksum) == "" {
		return NewValidationError("IMAGE_INVALID", "替换图像缺少校验值", "replacement.checksum", "不能为空")
	}

	for index := range g.Images {
		current := &g.Images[index]
		if current.ID != imageID {
			continue
		}

		// Replacements are retained as independent image rows so citations to
		// the original scan can still resolve through its existing identity.
		current.SupersededAt = &now
		replacement.ID = NewID("img")
		replacement.Revision = 1
		replacement.SourceID = current.SourceID
		replacement.UploadedBy = actor
		replacement.UploadedAt = now
		g.Images = append(g.Images, replacement)

		// Existing coordinates remain associated with their original scan.
		// Editors can add a new anchor if the replacement requires one.
		for anchorIndex := range g.Anchors {
			anchor := &g.Anchors[anchorIndex]
			if anchor.ImageID != imageID {
				continue
			}
			anchor.NeedsReview = false
		}
		g.touch(actor, "append replacement image revision", now)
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
	if imageRevision == 0 {
		return NewValidationError("IMAGE_REVISION_REQUIRED", "确认锚点需要图像版本", "image_revision", "必须大于零")
	}
	for index := range g.Anchors {
		anchor := &g.Anchors[index]
		if anchor.ID != anchorID {
			continue
		}
		matched := false
		for _, image := range g.Images {
			if image.ID == anchor.ImageID && image.Revision == imageRevision {
				matched = true
				break
			}
		}
		if !matched {
			return &ConflictError{Resource: "image anchor", Expected: imageRevision, Actual: anchor.ImageRevision}
		}
		anchor.NeedsReview = false
		anchor.ConfirmedBy = &actor
		anchor.ConfirmedAt = &now
		g.touch(actor, "confirm historical image anchor", now)
		return nil
	}
	return fmt.Errorf("anchor %s: %w", anchorID, ErrNotFound)
}

func (g *Glyph) AddReading(reading Reading, actor ID, now time.Time) error {
	if strings.TrimSpace(reading.Text) == "" || len(reading.EvidenceIDs) == 0 {
		return NewValidationError("READING_INVALID", "释读缺少内容或证据", "reading", "text 和 evidence_ids 必填")
	}
	if reading.ID == "" {
		reading.ID = NewID("rea")
	}
	reading.EvidenceIDs = copyIDs(reading.EvidenceIDs)
	g.Readings = append(g.Readings, reading)
	g.touch(actor, "add parallel reading", now)
	return nil
}

func (g *Glyph) ApprovedReadings() []Reading {
	result := make([]Reading, 0, len(g.Readings))
	for _, reading := range g.Readings {
		if reading.Approved {
			reading.EvidenceIDs = copyIDs(reading.EvidenceIDs)
			result = append(result, reading)
		}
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
