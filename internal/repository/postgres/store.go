package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type database interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type queries struct{ db database }

type Store struct {
	*queries
	pool *pgxpool.Pool
}

var _ application.Repository = (*Store)(nil)

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	config.MaxConns = 12
	config.MinConns = 1
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &Store{queries: &queries{db: pool}, pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) WithinTx(ctx context.Context, fn func(application.TxRepository) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := fn(&queries{db: tx}); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func marshal(value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode repository document: %w", err)
	}
	return data, nil
}

func decode[T any](data []byte) (*T, error) {
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("decode repository document: %w", err)
	}
	return &value, nil
}

func mapDatabaseError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return fmt.Errorf("%s: %w", postgresError.ConstraintName, domain.ErrDuplicate)
	}
	return err
}

func insertDocument(ctx context.Context, db database, table string, columns []string, values []any) error {
	placeholders := ""
	for index := range values {
		if index > 0 {
			placeholders += ","
		}
		placeholders += fmt.Sprintf("$%d", index+1)
	}
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, join(columns), placeholders)
	_, err := db.Exec(ctx, query, values...)
	return mapDatabaseError(err)
}

func updateDocument(ctx context.Context, db database, table string, id domain.ID, expected domain.Version, version domain.Version, data []byte, extras map[string]any) error {
	assignments := "data=$3, version=$4"
	args := []any{id.String(), int64(expected), data, int64(version)}
	for key, value := range extras {
		args = append(args, value)
		assignments += fmt.Sprintf(", %s=$%d", key, len(args))
	}
	query := fmt.Sprintf("UPDATE %s SET %s WHERE id=$1 AND version=$2", table, assignments)
	tag, err := db.Exec(ctx, query, args...)
	if err != nil {
		return mapDatabaseError(err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	var actual int64
	if err := db.QueryRow(ctx, fmt.Sprintf("SELECT version FROM %s WHERE id=$1", table), id.String()).Scan(&actual); err != nil {
		return mapDatabaseError(err)
	}
	return &domain.ConflictError{Resource: table, Expected: expected, Actual: domain.Version(actual)}
}

func join(values []string) string {
	result := ""
	for index, value := range values {
		if index > 0 {
			result += ","
		}
		result += value
	}
	return result
}

func (q *queries) GetGlyph(ctx context.Context, id domain.ID) (*domain.Glyph, error) {
	var data []byte
	if err := q.db.QueryRow(ctx, "SELECT data FROM glyphs WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.Glyph](data)
}

func (q *queries) SaveGlyph(ctx context.Context, value *domain.Glyph, expected domain.Version) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	if expected == 0 {
		return insertDocument(ctx, q.db, "glyphs", []string{"id", "project_id", "canonical", "script", "era", "version", "updated_at", "data"}, []any{value.ID.String(), value.ProjectID.String(), value.Canonical, value.Script, value.Era, int64(value.Version), value.UpdatedAt, data})
	}
	return updateDocument(ctx, q.db, "glyphs", value.ID, expected, value.Version, data, map[string]any{"canonical": value.Canonical, "script": value.Script, "era": value.Era, "updated_at": value.UpdatedAt})
}

func (q *queries) ListGlyphs(ctx context.Context, projectIDs []domain.ID) ([]*domain.Glyph, error) {
	query := "SELECT data FROM glyphs"
	args := []any{}
	if len(projectIDs) > 0 {
		values := make([]string, len(projectIDs))
		for index, id := range projectIDs {
			values[index] = id.String()
		}
		query += " WHERE project_id = ANY($1)"
		args = append(args, values)
	}
	query += " ORDER BY updated_at DESC, id"
	rows, err := q.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDocuments[domain.Glyph](rows)
}

func (q *queries) GetAnnotation(ctx context.Context, id domain.ID) (*domain.Annotation, error) {
	var data []byte
	if err := q.db.QueryRow(ctx, "SELECT data FROM annotations WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.Annotation](data)
}

func (q *queries) SaveAnnotation(ctx context.Context, value *domain.Annotation, expected domain.Version) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	if expected == 0 {
		return insertDocument(ctx, q.db, "annotations", []string{"id", "project_id", "glyph_id", "author_id", "status", "annotation_type", "version", "updated_at", "data"}, []any{value.ID.String(), value.ProjectID.String(), value.GlyphID.String(), value.AuthorID.String(), string(value.Status), string(value.Type), int64(value.Version), value.UpdatedAt, data})
	}
	return updateDocument(ctx, q.db, "annotations", value.ID, expected, value.Version, data, map[string]any{"status": string(value.Status), "updated_at": value.UpdatedAt})
}

func (q *queries) ListAnnotations(ctx context.Context, projectID domain.ID, statuses []domain.AnnotationStatus) ([]*domain.Annotation, error) {
	query := "SELECT data FROM annotations WHERE ($1='' OR project_id=$1)"
	args := []any{projectID.String()}
	if len(statuses) > 0 {
		values := make([]string, len(statuses))
		for index, status := range statuses {
			values[index] = string(status)
		}
		query += " AND status = ANY($2)"
		args = append(args, values)
	}
	query += " ORDER BY updated_at DESC, id"
	rows, err := q.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDocuments[domain.Annotation](rows)
}

func (q *queries) SaveOpinion(ctx context.Context, value domain.ReviewOpinion) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	return insertDocument(ctx, q.db, "review_opinions", []string{"id", "annotation_id", "reviewer_id", "recommendation", "created_at", "data"}, []any{value.ID.String(), value.AnnotationID.String(), value.ReviewerID.String(), string(value.Recommendation), value.CreatedAt, data})
}

func (q *queries) ListOpinions(ctx context.Context, annotationID domain.ID) ([]domain.ReviewOpinion, error) {
	rows, err := q.db.Query(ctx, "SELECT data FROM review_opinions WHERE annotation_id=$1 ORDER BY created_at,id", annotationID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values, err := scanDocuments[domain.ReviewOpinion](rows)
	if err != nil {
		return nil, err
	}
	result := make([]domain.ReviewOpinion, len(values))
	for index, value := range values {
		result[index] = *value
	}
	return result, nil
}

func (q *queries) GetAdjudication(ctx context.Context, id domain.ID) (*domain.Adjudication, error) {
	var data []byte
	if err := q.db.QueryRow(ctx, "SELECT data FROM adjudications WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.Adjudication](data)
}

func (q *queries) SaveAdjudication(ctx context.Context, value *domain.Adjudication, expected domain.Version) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	if expected == 0 {
		return insertDocument(ctx, q.db, "adjudications", []string{"id", "annotation_id", "status", "version", "created_at", "data"}, []any{value.ID.String(), value.AnnotationID.String(), string(value.Status), int64(value.Version), value.CreatedAt, data})
	}
	return updateDocument(ctx, q.db, "adjudications", value.ID, expected, value.Version, data, map[string]any{"status": string(value.Status)})
}

func (q *queries) GetProject(ctx context.Context, id domain.ID) (*domain.ResearchProject, error) {
	var data []byte
	if err := q.db.QueryRow(ctx, "SELECT data FROM research_projects WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.ResearchProject](data)
}

func (q *queries) SaveProject(ctx context.Context, value *domain.ResearchProject, expected domain.Version) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	if expected == 0 {
		return insertDocument(ctx, q.db, "research_projects", []string{"id", "owner_id", "name", "visibility", "version", "updated_at", "data"}, []any{value.ID.String(), value.OwnerID.String(), value.Name, string(value.Visibility), int64(value.Version), value.UpdatedAt, data})
	}
	return updateDocument(ctx, q.db, "research_projects", value.ID, expected, value.Version, data, map[string]any{"name": value.Name, "visibility": string(value.Visibility), "updated_at": value.UpdatedAt})
}

func (q *queries) GetTask(ctx context.Context, id domain.ID) (*domain.ResearchTask, error) {
	var data []byte
	if err := q.db.QueryRow(ctx, "SELECT data FROM research_tasks WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.ResearchTask](data)
}

func (q *queries) SaveTask(ctx context.Context, value *domain.ResearchTask, expected domain.Version) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	if expected == 0 {
		return insertDocument(ctx, q.db, "research_tasks", []string{"id", "project_id", "assignee_id", "status", "due_at", "reminder_at", "reminder_sent", "version", "updated_at", "data"}, []any{value.ID.String(), value.ProjectID.String(), value.AssigneeID.String(), string(value.Status), value.DueAt, value.ReminderAt, value.ReminderSent, int64(value.Version), value.UpdatedAt, data})
	}
	return updateDocument(ctx, q.db, "research_tasks", value.ID, expected, value.Version, data, map[string]any{"status": string(value.Status), "reminder_sent": value.ReminderSent, "updated_at": value.UpdatedAt})
}

func (q *queries) ListReminderTasks(ctx context.Context, before time.Time, limit int) ([]*domain.ResearchTask, error) {
	if limit < 1 || limit > 500 {
		limit = 100
	}
	rows, err := q.db.Query(ctx, "SELECT data FROM research_tasks WHERE reminder_sent=false AND reminder_at <= $1 AND status NOT IN ('done','cancelled') ORDER BY reminder_at,id LIMIT $2", before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDocuments[domain.ResearchTask](rows)
}

func (q *queries) GetFavoriteFolder(ctx context.Context, id domain.ID) (*domain.FavoriteFolder, error) {
	var data []byte
	if err := q.db.QueryRow(ctx, "SELECT data FROM favorite_folders WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.FavoriteFolder](data)
}

func (q *queries) SaveFavoriteFolder(ctx context.Context, value *domain.FavoriteFolder, expected domain.Version) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	if expected == 0 {
		return insertDocument(ctx, q.db, "favorite_folders", []string{"id", "owner_id", "name", "version", "data"}, []any{value.ID.String(), value.OwnerID.String(), value.Name, int64(value.Version), data})
	}
	return updateDocument(ctx, q.db, "favorite_folders", value.ID, expected, value.Version, data, map[string]any{"name": value.Name})
}

func (q *queries) ListFavoriteFolders(ctx context.Context, owner domain.ID) ([]*domain.FavoriteFolder, error) {
	rows, err := q.db.Query(ctx, "SELECT data FROM favorite_folders WHERE owner_id=$1 ORDER BY name,id", owner.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDocuments[domain.FavoriteFolder](rows)
}

func (q *queries) SaveSnapshot(ctx context.Context, value *domain.AnnotationSnapshot) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	return insertDocument(ctx, q.db, "annotation_snapshots", []string{"id", "annotation_id", "annotation_version", "created_at", "data"}, []any{value.ID.String(), value.AnnotationID.String(), int64(value.AnnotationVersion), value.CreatedAt, data})
}

func (q *queries) GetSnapshot(ctx context.Context, id domain.ID) (*domain.AnnotationSnapshot, error) {
	var data []byte
	if err := q.db.QueryRow(ctx, "SELECT data FROM annotation_snapshots WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.AnnotationSnapshot](data)
}

func (q *queries) ListSnapshots(ctx context.Context, annotationID domain.ID) ([]*domain.AnnotationSnapshot, error) {
	rows, err := q.db.Query(ctx, "SELECT data FROM annotation_snapshots WHERE annotation_id=$1 ORDER BY annotation_version,id", annotationID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDocuments[domain.AnnotationSnapshot](rows)
}

func (q *queries) SaveExport(ctx context.Context, value *domain.ExportRequest) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	ioCtx := application.ExportIOContext(ctx)
	tag, err := q.db.Exec(ioCtx, `INSERT INTO exports (id,project_id,requested_by,status,created_at,data) VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (id) DO UPDATE SET status=EXCLUDED.status,data=EXCLUDED.data`, value.ID.String(), value.ProjectID.String(), value.RequestedBy.String(), string(value.Status), value.CreatedAt, data)
	if err != nil {
		return mapDatabaseError(err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("save export: no row affected")
	}
	return nil
}

func (q *queries) GetExport(ctx context.Context, id domain.ID) (*domain.ExportRequest, error) {
	var data []byte
	if err := q.db.QueryRow(application.ExportIOContext(ctx), "SELECT data FROM exports WHERE id=$1", id.String()).Scan(&data); err != nil {
		return nil, mapDatabaseError(err)
	}
	return decode[domain.ExportRequest](data)
}

func (q *queries) AppendAudit(ctx context.Context, value domain.AuditEvent) error {
	data, err := marshal(value)
	if err != nil {
		return err
	}
	return insertDocument(ctx, q.db, "audit_events", []string{"id", "project_id", "actor_id", "action", "resource", "resource_id", "request_id", "occurred_at", "data"}, []any{value.ID.String(), value.ProjectID.String(), value.ActorID.String(), value.Action, value.Resource, value.ResourceID.String(), value.RequestID, value.OccurredAt, data})
}

func scanDocuments[T any](rows pgx.Rows) ([]*T, error) {
	result := make([]*T, 0)
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		value, err := decode[T](data)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func SortProjects(values []*domain.ResearchProject) {
	sort.Slice(values, func(i, j int) bool { return values[i].Name < values[j].Name })
}
