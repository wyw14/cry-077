package application

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/wyw14/cry-077/internal/domain"
)

type IdempotencyIdentity struct {
	ActorID domain.ID
	Method  string
	Route   string
	Key     string
}

func (i IdempotencyIdentity) Scope() string {
	return strings.Join([]string{i.ActorID.String(), i.Method, i.Route, i.Key}, ":")
}

type Repository interface {
	WithinTx(ctx context.Context, fn func(TxRepository) error) error
	TxRepository
}

type TxRepository interface {
	GetGlyph(ctx context.Context, id domain.ID) (*domain.Glyph, error)
	SaveGlyph(ctx context.Context, glyph *domain.Glyph, expected domain.Version) error
	ListGlyphs(ctx context.Context, projectIDs []domain.ID) ([]*domain.Glyph, error)

	GetAnnotation(ctx context.Context, id domain.ID) (*domain.Annotation, error)
	SaveAnnotation(ctx context.Context, annotation *domain.Annotation, expected domain.Version) error
	ListAnnotations(ctx context.Context, projectID domain.ID, statuses []domain.AnnotationStatus) ([]*domain.Annotation, error)

	SaveOpinion(ctx context.Context, opinion domain.ReviewOpinion) error
	ListOpinions(ctx context.Context, annotationID domain.ID) ([]domain.ReviewOpinion, error)
	GetAdjudication(ctx context.Context, id domain.ID) (*domain.Adjudication, error)
	SaveAdjudication(ctx context.Context, adjudication *domain.Adjudication, expected domain.Version) error

	GetProject(ctx context.Context, id domain.ID) (*domain.ResearchProject, error)
	SaveProject(ctx context.Context, project *domain.ResearchProject, expected domain.Version) error
	GetTask(ctx context.Context, id domain.ID) (*domain.ResearchTask, error)
	SaveTask(ctx context.Context, task *domain.ResearchTask, expected domain.Version) error
	ListReminderTasks(ctx context.Context, before time.Time, limit int) ([]*domain.ResearchTask, error)

	GetFavoriteFolder(ctx context.Context, id domain.ID) (*domain.FavoriteFolder, error)
	SaveFavoriteFolder(ctx context.Context, folder *domain.FavoriteFolder, expected domain.Version) error
	ListFavoriteFolders(ctx context.Context, owner domain.ID) ([]*domain.FavoriteFolder, error)

	SaveSnapshot(ctx context.Context, snapshot *domain.AnnotationSnapshot) error
	GetSnapshot(ctx context.Context, id domain.ID) (*domain.AnnotationSnapshot, error)
	ListSnapshots(ctx context.Context, annotationID domain.ID) ([]*domain.AnnotationSnapshot, error)

	SaveExport(ctx context.Context, request *domain.ExportRequest) error
	GetExport(ctx context.Context, id domain.ID) (*domain.ExportRequest, error)
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

type SearchIndexer interface {
	IndexGlyph(ctx context.Context, glyph *domain.Glyph) error
	RemoveGlyph(ctx context.Context, glyphID domain.ID) error
}

type AttachmentMeta struct {
	Key       string
	MediaType string
	Size      int64
	Checksum  string
}

type FileStore interface {
	Put(ctx context.Context, projectID domain.ID, name, mediaType string, reader io.Reader, maxBytes int64) (AttachmentMeta, error)
	Open(ctx context.Context, key string) (io.ReadCloser, AttachmentMeta, error)
	Delete(ctx context.Context, key string) error
}

type Notification struct {
	RecipientID domain.ID
	Kind        string
	Subject     string
	Body        string
	ResourceID  domain.ID
	CreatedAt   time.Time
}

type Notifier interface {
	Send(ctx context.Context, notification Notification) error
}

type Clock interface {
	Now() time.Time
}

type ExportEncoder interface {
	Encode(ctx context.Context, request *domain.ExportRequest, glyphs []*domain.Glyph) (io.ReadCloser, string, error)
}
