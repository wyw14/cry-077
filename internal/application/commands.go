package application

import (
	"time"

	"github.com/wyw14/cry-077/internal/domain"
)

type CreateGlyphCommand struct {
	ProjectID   domain.ID
	Canonical   string
	Script      string
	Era         string
	Description string
	Sources     []domain.SourceReference
}

type ReplaceImageCommand struct {
	GlyphID    domain.ID
	ImageID    domain.ID
	StorageKey string
	MediaType  string
	Width      int
	Height     int
	Checksum   string
	Expected   domain.Version
}

type SaveDraftCommand struct {
	AnnotationID domain.ID
	Candidates   []domain.CandidateMeaning
	Evidence     []domain.Evidence
	Notes        string
	Expected     domain.Version
}

type SubmitAnnotationCommand struct {
	AnnotationID domain.ID
	Expected     domain.Version
}

type ReviewCommand struct {
	AnnotationID   domain.ID
	Recommendation domain.ReviewRecommendation
	CandidateIDs   []domain.ID
	Evidence       []domain.Evidence
	Comment        string
	Expected       domain.Version
}

type SearchGlyphsQuery struct {
	Actor  domain.Actor
	Filter domain.GlyphSearchFilter
	Page   domain.PageRequest
}

type CreateTaskCommand struct {
	ProjectID    domain.ID
	GlyphID      *domain.ID
	AnnotationID *domain.ID
	Title        string
	AssigneeID   domain.ID
	DueAt        time.Time
}

type RequestExportCommand struct {
	ProjectID         domain.ID
	Format            domain.ExportFormat
	Fields            []string
	GlyphIDs          []domain.ID
	Purpose           string
	IncludeRestricted bool
}

type RequestContext struct {
	Actor     domain.Actor
	RequestID string
}
