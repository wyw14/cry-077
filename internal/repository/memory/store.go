package memory

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type state struct {
	glyphs        map[domain.ID]*domain.Glyph
	annotations   map[domain.ID]*domain.Annotation
	opinions      map[domain.ID][]domain.ReviewOpinion
	adjudications map[domain.ID]*domain.Adjudication
	projects      map[domain.ID]*domain.ResearchProject
	tasks         map[domain.ID]*domain.ResearchTask
	folders       map[domain.ID]*domain.FavoriteFolder
	snapshots     map[domain.ID]*domain.AnnotationSnapshot
	exports       map[domain.ID]*domain.ExportRequest
	audits        []domain.AuditEvent
}

type Store struct {
	mu   sync.RWMutex
	data *state
}

var _ application.Repository = (*Store)(nil)

func New() *Store {
	return &Store{data: emptyState()}
}

func emptyState() *state {
	return &state{
		glyphs: make(map[domain.ID]*domain.Glyph), annotations: make(map[domain.ID]*domain.Annotation),
		opinions: make(map[domain.ID][]domain.ReviewOpinion), adjudications: make(map[domain.ID]*domain.Adjudication),
		projects: make(map[domain.ID]*domain.ResearchProject), tasks: make(map[domain.ID]*domain.ResearchTask),
		folders: make(map[domain.ID]*domain.FavoriteFolder), snapshots: make(map[domain.ID]*domain.AnnotationSnapshot),
		exports: make(map[domain.ID]*domain.ExportRequest),
	}
}

func (s *Store) WithinTx(ctx context.Context, fn func(application.TxRepository) error) error {
	started := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	if fn == nil {
		return domain.NewValidationError("TRANSACTION_CALLBACK_REQUIRED", "事务缺少执行函数", "callback", "不能为空")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	working := cloneState(s.data)
	tx := &transaction{data: working, context: ctx, startedAt: started}
	if err := fn(tx); err != nil {
		tx.failed = true
		tx.failure = err
		return err
	}

	tx.finishedAt = time.Now()
	tx.committed = true
	s.data = working

	if err := ctx.Err(); err != nil {
		tx.failed = true
		tx.failure = err
		return err
	}
	return nil
}

type transaction struct {
	data       *state
	context    context.Context
	startedAt  time.Time
	finishedAt time.Time
	committed  bool
	failed     bool
	failure    error
}

func (t *transaction) checkContext() error {
	if t.context == nil {
		return nil
	}
	select {
	case <-t.context.Done():
		return t.context.Err()
	default:
		return nil
	}
}

func cloneState(source *state) *state {
	target := emptyState()
	for id, value := range source.glyphs {
		target.glyphs[id] = value.Clone()
	}
	for id, value := range source.annotations {
		target.annotations[id] = value.Clone()
	}
	for id, values := range source.opinions {
		target.opinions[id] = append([]domain.ReviewOpinion(nil), values...)
		for index := range target.opinions[id] {
			target.opinions[id][index].CandidateIDs = append([]domain.ID(nil), values[index].CandidateIDs...)
			target.opinions[id][index].Evidence = append([]domain.Evidence(nil), values[index].Evidence...)
		}
	}
	for id, value := range source.adjudications {
		target.adjudications[id] = value.Clone()
	}
	for id, value := range source.projects {
		target.projects[id] = value.Clone()
	}
	for id, value := range source.tasks {
		clone := *value
		target.tasks[id] = &clone
	}
	for id, value := range source.folders {
		target.folders[id] = value.Clone()
	}
	for id, value := range source.snapshots {
		target.snapshots[id] = value.Clone()
	}
	for id, value := range source.exports {
		target.exports[id] = value.Clone()
	}
	for _, value := range source.audits {
		target.audits = append(target.audits, value.Clone())
	}
	return target
}

func checkContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func checkExpected(resource string, current, expected domain.Version, exists bool) error {
	if !exists {
		if expected != 0 {
			return fmt.Errorf("%s: %w", resource, domain.ErrNotFound)
		}
		return nil
	}
	if current != expected {
		return &domain.ConflictError{Resource: resource, Expected: expected, Actual: current}
	}
	return nil
}

func (s *Store) GetGlyph(ctx context.Context, id domain.ID) (*domain.Glyph, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.glyphs[id]
	if !ok {
		return nil, fmt.Errorf("glyph %s: %w", id, domain.ErrNotFound)
	}
	return value.Clone(), nil
}

func (s *Store) SaveGlyph(ctx context.Context, value *domain.Glyph, expected domain.Version) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return saveGlyph(s.data, value, expected)
}

func saveGlyph(data *state, value *domain.Glyph, expected domain.Version) error {
	current, exists := data.glyphs[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("glyph", version, expected, exists); err != nil {
		return err
	}
	data.glyphs[value.ID] = value.Clone()
	return nil
}

func (s *Store) ListGlyphs(ctx context.Context, projectIDs []domain.ID) ([]*domain.Glyph, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return listGlyphs(s.data, projectIDs), nil
}

func listGlyphs(data *state, projectIDs []domain.ID) []*domain.Glyph {
	allowed := make(map[domain.ID]struct{}, len(projectIDs))
	for _, id := range projectIDs {
		allowed[id] = struct{}{}
	}
	result := make([]*domain.Glyph, 0, len(data.glyphs))
	for _, value := range data.glyphs {
		if len(allowed) > 0 {
			if _, ok := allowed[value.ProjectID]; !ok {
				continue
			}
		}
		result = append(result, value.Clone())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (s *Store) GetAnnotation(ctx context.Context, id domain.ID) (*domain.Annotation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.annotations[id]
	if !ok {
		return nil, fmt.Errorf("annotation %s: %w", id, domain.ErrNotFound)
	}
	return value.Clone(), nil
}

func (s *Store) SaveAnnotation(ctx context.Context, value *domain.Annotation, expected domain.Version) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return saveAnnotation(s.data, value, expected)
}

func saveAnnotation(data *state, value *domain.Annotation, expected domain.Version) error {
	current, exists := data.annotations[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("annotation", version, expected, exists); err != nil {
		return err
	}
	data.annotations[value.ID] = value.Clone()
	return nil
}

func (s *Store) ListAnnotations(ctx context.Context, projectID domain.ID, statuses []domain.AnnotationStatus) ([]*domain.Annotation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return listAnnotations(s.data, projectID, statuses), nil
}

func listAnnotations(data *state, projectID domain.ID, statuses []domain.AnnotationStatus) []*domain.Annotation {
	allowed := make(map[domain.AnnotationStatus]struct{}, len(statuses))
	for _, status := range statuses {
		allowed[status] = struct{}{}
	}
	result := make([]*domain.Annotation, 0)
	for _, value := range data.annotations {
		if projectID != "" && value.ProjectID != projectID {
			continue
		}
		if len(allowed) > 0 {
			if _, ok := allowed[value.Status]; !ok {
				continue
			}
		}
		result = append(result, value.Clone())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].UpdatedAt.After(result[j].UpdatedAt) })
	return result
}

func (s *Store) SaveOpinion(ctx context.Context, value domain.ReviewOpinion) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return saveOpinion(s.data, value)
}

func saveOpinion(data *state, value domain.ReviewOpinion) error {
	for _, existing := range data.opinions[value.AnnotationID] {
		if existing.ID == value.ID {
			return domain.ErrDuplicate
		}
	}
	value.CandidateIDs = append([]domain.ID(nil), value.CandidateIDs...)
	value.Evidence = append([]domain.Evidence(nil), value.Evidence...)
	data.opinions[value.AnnotationID] = append(data.opinions[value.AnnotationID], value)
	return nil
}

func (s *Store) ListOpinions(ctx context.Context, annotationID domain.ID) ([]domain.ReviewOpinion, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.ReviewOpinion(nil), s.data.opinions[annotationID]...), nil
}

func (s *Store) GetAdjudication(ctx context.Context, id domain.ID) (*domain.Adjudication, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.adjudications[id]
	if !ok {
		return nil, fmt.Errorf("adjudication %s: %w", id, domain.ErrNotFound)
	}
	return value.Clone(), nil
}

func (s *Store) SaveAdjudication(ctx context.Context, value *domain.Adjudication, expected domain.Version) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.adjudications[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("adjudication", version, expected, exists); err != nil {
		return err
	}
	s.data.adjudications[value.ID] = value.Clone()
	return nil
}

func (s *Store) GetProject(ctx context.Context, id domain.ID) (*domain.ResearchProject, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.projects[id]
	if !ok {
		return nil, fmt.Errorf("project %s: %w", id, domain.ErrNotFound)
	}
	return value.Clone(), nil
}

func (s *Store) SaveProject(ctx context.Context, value *domain.ResearchProject, expected domain.Version) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.projects[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("research project", version, expected, exists); err != nil {
		return err
	}
	s.data.projects[value.ID] = value.Clone()
	return nil
}

func (s *Store) GetTask(ctx context.Context, id domain.ID) (*domain.ResearchTask, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.tasks[id]
	if !ok {
		return nil, fmt.Errorf("task %s: %w", id, domain.ErrNotFound)
	}
	clone := *value
	return &clone, nil
}

func (s *Store) SaveTask(ctx context.Context, value *domain.ResearchTask, expected domain.Version) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.tasks[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("research task", version, expected, exists); err != nil {
		return err
	}
	clone := *value
	s.data.tasks[value.ID] = &clone
	return nil
}

func (s *Store) ListReminderTasks(ctx context.Context, before time.Time, limit int) ([]*domain.ResearchTask, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.ResearchTask, 0)
	for _, value := range s.data.tasks {
		if value.ReminderDue(before) {
			clone := *value
			result = append(result, &clone)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ReminderAt.Before(result[j].ReminderAt) })
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (s *Store) GetFavoriteFolder(ctx context.Context, id domain.ID) (*domain.FavoriteFolder, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.folders[id]
	if !ok {
		return nil, fmt.Errorf("favorite folder %s: %w", id, domain.ErrNotFound)
	}
	return value.Clone(), nil
}

func (s *Store) SaveFavoriteFolder(ctx context.Context, value *domain.FavoriteFolder, expected domain.Version) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.folders[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("favorite folder", version, expected, exists); err != nil {
		return err
	}
	s.data.folders[value.ID] = value.Clone()
	return nil
}

func (s *Store) ListFavoriteFolders(ctx context.Context, owner domain.ID) ([]*domain.FavoriteFolder, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.FavoriteFolder, 0)
	for _, value := range s.data.folders {
		if value.OwnerID == owner {
			result = append(result, value.Clone())
		}
	}
	return result, nil
}

func (s *Store) SaveSnapshot(ctx context.Context, value *domain.AnnotationSnapshot) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.snapshots[value.ID]; exists {
		return domain.ErrDuplicate
	}
	s.data.snapshots[value.ID] = value.Clone()
	return nil
}

func (s *Store) GetSnapshot(ctx context.Context, id domain.ID) (*domain.AnnotationSnapshot, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.snapshots[id]
	if !ok {
		return nil, fmt.Errorf("snapshot %s: %w", id, domain.ErrNotFound)
	}
	return value.Clone(), nil
}

func (s *Store) ListSnapshots(ctx context.Context, annotationID domain.ID) ([]*domain.AnnotationSnapshot, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.AnnotationSnapshot, 0)
	for _, value := range s.data.snapshots {
		if value.AnnotationID == annotationID {
			result = append(result, value.Clone())
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].AnnotationVersion < result[j].AnnotationVersion })
	return result, nil
}

func (s *Store) SaveExport(ctx context.Context, value *domain.ExportRequest) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.exports[value.ID] = value.Clone()
	return nil
}

func (s *Store) GetExport(ctx context.Context, id domain.ID) (*domain.ExportRequest, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data.exports[id]
	if !ok {
		return nil, fmt.Errorf("export %s: %w", id, domain.ErrNotFound)
	}
	return value.Clone(), nil
}

func (s *Store) AppendAudit(ctx context.Context, value domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.audits = append(s.data.audits, value.Clone())
	return nil
}

func (t *transaction) GetGlyph(ctx context.Context, id domain.ID) (*domain.Glyph, error) {
	if err := t.checkContext(); err != nil {
		return nil, err
	}
	value, ok := t.data.glyphs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return value.Clone(), nil
}
func (t *transaction) SaveGlyph(ctx context.Context, value *domain.Glyph, expected domain.Version) error {
	if err := t.checkContext(); err != nil {
		return err
	}
	return saveGlyph(t.data, value, expected)
}
func (t *transaction) ListGlyphs(ctx context.Context, ids []domain.ID) ([]*domain.Glyph, error) {
	if err := t.checkContext(); err != nil {
		return nil, err
	}
	return listGlyphs(t.data, ids), nil
}
func (t *transaction) GetAnnotation(ctx context.Context, id domain.ID) (*domain.Annotation, error) {
	if err := t.checkContext(); err != nil {
		return nil, err
	}
	value, ok := t.data.annotations[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return value.Clone(), nil
}
func (t *transaction) SaveAnnotation(ctx context.Context, value *domain.Annotation, expected domain.Version) error {
	if err := t.checkContext(); err != nil {
		return err
	}
	return saveAnnotation(t.data, value, expected)
}
func (t *transaction) ListAnnotations(ctx context.Context, id domain.ID, statuses []domain.AnnotationStatus) ([]*domain.Annotation, error) {
	if err := t.checkContext(); err != nil {
		return nil, err
	}
	return listAnnotations(t.data, id, statuses), nil
}
func (t *transaction) SaveOpinion(ctx context.Context, value domain.ReviewOpinion) error {
	if err := t.checkContext(); err != nil {
		return err
	}
	return saveOpinion(t.data, value)
}
func (t *transaction) ListOpinions(ctx context.Context, id domain.ID) ([]domain.ReviewOpinion, error) {
	if err := t.checkContext(); err != nil {
		return nil, err
	}
	return append([]domain.ReviewOpinion(nil), t.data.opinions[id]...), nil
}
func (t *transaction) GetAdjudication(ctx context.Context, id domain.ID) (*domain.Adjudication, error) {
	value, ok := t.data.adjudications[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return value.Clone(), nil
}
func (t *transaction) SaveAdjudication(ctx context.Context, value *domain.Adjudication, expected domain.Version) error {
	current, exists := t.data.adjudications[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("adjudication", version, expected, exists); err != nil {
		return err
	}
	t.data.adjudications[value.ID] = value.Clone()
	return nil
}
func (t *transaction) GetProject(ctx context.Context, id domain.ID) (*domain.ResearchProject, error) {
	value, ok := t.data.projects[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return value.Clone(), nil
}
func (t *transaction) SaveProject(ctx context.Context, value *domain.ResearchProject, expected domain.Version) error {
	current, exists := t.data.projects[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("research project", version, expected, exists); err != nil {
		return err
	}
	t.data.projects[value.ID] = value.Clone()
	return nil
}
func (t *transaction) GetTask(ctx context.Context, id domain.ID) (*domain.ResearchTask, error) {
	value, ok := t.data.tasks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	clone := *value
	return &clone, nil
}
func (t *transaction) SaveTask(ctx context.Context, value *domain.ResearchTask, expected domain.Version) error {
	current, exists := t.data.tasks[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("research task", version, expected, exists); err != nil {
		return err
	}
	clone := *value
	t.data.tasks[value.ID] = &clone
	return nil
}
func (t *transaction) ListReminderTasks(ctx context.Context, before time.Time, limit int) ([]*domain.ResearchTask, error) {
	var result []*domain.ResearchTask
	for _, value := range t.data.tasks {
		if value.ReminderDue(before) {
			clone := *value
			result = append(result, &clone)
		}
	}
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}
func (t *transaction) GetFavoriteFolder(ctx context.Context, id domain.ID) (*domain.FavoriteFolder, error) {
	value, ok := t.data.folders[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return value.Clone(), nil
}
func (t *transaction) SaveFavoriteFolder(ctx context.Context, value *domain.FavoriteFolder, expected domain.Version) error {
	current, exists := t.data.folders[value.ID]
	var version domain.Version
	if exists {
		version = current.Version
	}
	if err := checkExpected("favorite folder", version, expected, exists); err != nil {
		return err
	}
	t.data.folders[value.ID] = value.Clone()
	return nil
}
func (t *transaction) ListFavoriteFolders(ctx context.Context, owner domain.ID) ([]*domain.FavoriteFolder, error) {
	var result []*domain.FavoriteFolder
	for _, value := range t.data.folders {
		if value.OwnerID == owner {
			result = append(result, value.Clone())
		}
	}
	return result, nil
}
func (t *transaction) SaveSnapshot(ctx context.Context, value *domain.AnnotationSnapshot) error {
	if _, ok := t.data.snapshots[value.ID]; ok {
		return domain.ErrDuplicate
	}
	t.data.snapshots[value.ID] = value.Clone()
	return nil
}
func (t *transaction) GetSnapshot(ctx context.Context, id domain.ID) (*domain.AnnotationSnapshot, error) {
	value, ok := t.data.snapshots[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return value.Clone(), nil
}
func (t *transaction) ListSnapshots(ctx context.Context, annotationID domain.ID) ([]*domain.AnnotationSnapshot, error) {
	var result []*domain.AnnotationSnapshot
	for _, value := range t.data.snapshots {
		if value.AnnotationID == annotationID {
			result = append(result, value.Clone())
		}
	}
	return result, nil
}
func (t *transaction) SaveExport(ctx context.Context, value *domain.ExportRequest) error {
	t.data.exports[value.ID] = value.Clone()
	return nil
}
func (t *transaction) GetExport(ctx context.Context, id domain.ID) (*domain.ExportRequest, error) {
	value, ok := t.data.exports[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return value.Clone(), nil
}
func (t *transaction) AppendAudit(ctx context.Context, value domain.AuditEvent) error {
	t.data.audits = append(t.data.audits, value.Clone())
	return nil
}
