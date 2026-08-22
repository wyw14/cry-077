package service

import (
	"context"
	"sort"
	"strings"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type SearchService struct{ repository application.Repository }

func NewSearchService(repository application.Repository) *SearchService {
	return &SearchService{repository: repository}
}

func (s *SearchService) Search(ctx context.Context, query application.SearchGlyphsQuery) (domain.SearchPage, error) {
	if err := query.Filter.Validate(); err != nil {
		return domain.SearchPage{}, err
	}
	page, err := query.Page.Normalize(map[string]struct{}{"updated_at": {}, "canonical": {}, "era": {}, "script": {}})
	if err != nil {
		return domain.SearchPage{}, err
	}
	projectIDs := make([]domain.ID, 0, len(query.Filter.ProjectIDs))
	for _, id := range query.Filter.ProjectIDs {
		if query.Actor.CanAccessProject(id) {
			projectIDs = append(projectIDs, id)
		}
	}
	if len(query.Filter.ProjectIDs) > 0 && len(projectIDs) == 0 {
		return domain.SearchPage{}, domain.ErrForbidden
	}
	if len(projectIDs) == 0 {
		projectIDs = append(projectIDs, query.Actor.ProjectIDs...)
	}
	glyphs, err := s.repository.ListGlyphs(ctx, projectIDs)
	if err != nil {
		return domain.SearchPage{}, err
	}
	annotationStates, err := s.annotationStatesByGlyph(ctx, glyphs, query.Filter)
	if err != nil {
		return domain.SearchPage{}, err
	}
	favorites := make(map[domain.ID]struct{})
	folders, err := s.repository.ListFavoriteFolders(ctx, query.Actor.ID)
	if err != nil {
		return domain.SearchPage{}, err
	}
	for _, folder := range folders {
		for _, id := range folder.GlyphIDs {
			favorites[id] = struct{}{}
		}
	}
	sortGlyphCandidates(glyphs, page.SortBy, page.Direction)
	window, err := domain.NewSearchWindow(page, len(glyphs))
	if err != nil {
		return domain.SearchPage{}, err
	}
	windowGlyphs, err := window.SliceGlyphs(glyphs)
	if err != nil {
		return domain.SearchPage{}, err
	}
	hits := make([]domain.SearchHit, 0, len(windowGlyphs))
	for _, glyph := range windowGlyphs {
		matched, fields := matchesGlyph(glyph, query.Filter, annotationStates[glyph.ID])
		if !matched {
			continue
		}
		_, favorite := favorites[glyph.ID]
		if query.Filter.OnlyFavorites && !favorite {
			continue
		}
		hits = append(hits, domain.SearchHit{Glyph: glyph.Clone(), MatchedFields: fields, Favorite: favorite})
	}
	sortHits(hits, page.SortBy, page.Direction)
	total := window.TotalAfterFiltering(len(hits))
	return domain.SearchPage{Items: hits, Page: page.Page, PageSize: page.PageSize, Total: total, FilterEcho: query.Filter}, nil
}

func sortGlyphCandidates(values []*domain.Glyph, field string, direction domain.SortDirection) {
	sort.SliceStable(values, func(i, j int) bool {
		left, right := values[i], values[j]
		less := false
		switch field {
		case "canonical":
			less = left.Canonical < right.Canonical
		case "era":
			less = left.Era < right.Era
		case "script":
			less = left.Script < right.Script
		default:
			less = left.UpdatedAt.Before(right.UpdatedAt)
		}
		if direction == domain.SortDescending {
			return !less && left.ID != right.ID
		}
		return less
	})
}

func (s *SearchService) annotationStatesByGlyph(ctx context.Context, glyphs []*domain.Glyph, filter domain.GlyphSearchFilter) (map[domain.ID]map[domain.AnnotationStatus]struct{}, error) {
	states := make(map[domain.ID]map[domain.AnnotationStatus]struct{})
	if len(filter.AnnotationStates) == 0 {
		return states, nil
	}
	projects := make(map[domain.ID]struct{})
	for _, glyph := range glyphs {
		projects[glyph.ProjectID] = struct{}{}
	}
	for projectID := range projects {
		annotations, err := s.repository.ListAnnotations(ctx, projectID, filter.AnnotationStates)
		if err != nil {
			return nil, err
		}
		for _, annotation := range annotations {
			if states[annotation.GlyphID] == nil {
				states[annotation.GlyphID] = make(map[domain.AnnotationStatus]struct{})
			}
			states[annotation.GlyphID][annotation.Status] = struct{}{}
		}
	}
	return states, nil
}

func matchesGlyph(glyph *domain.Glyph, filter domain.GlyphSearchFilter, annotationStates map[domain.AnnotationStatus]struct{}) (bool, []string) {
	if !containsString(filter.Scripts, glyph.Script) || !containsString(filter.Eras, glyph.Era) {
		return false, nil
	}
	if !matchesReliability(glyph, filter.Reliabilities) {
		return false, nil
	}
	if len(filter.AnnotationStates) > 0 && len(annotationStates) == 0 {
		return false, nil
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	if query == "" {
		return true, nil
	}
	fields := make([]string, 0, 4)
	if strings.Contains(strings.ToLower(glyph.Canonical), query) {
		fields = append(fields, "canonical")
	}
	if strings.Contains(strings.ToLower(glyph.Description), query) {
		fields = append(fields, "description")
	}
	for _, source := range glyph.Sources {
		if strings.Contains(strings.ToLower(source.Title+" "+source.Shelfmark), query) {
			fields = append(fields, "source")
			break
		}
	}
	for _, reading := range glyph.Readings {
		if strings.Contains(strings.ToLower(reading.Text+" "+reading.Gloss), query) {
			fields = append(fields, "reading")
			break
		}
	}
	return len(fields) > 0, fields
}

func matchesReliability(glyph *domain.Glyph, allowed []domain.Reliability) bool {
	if len(allowed) == 0 {
		return true
	}
	values := make(map[domain.Reliability]struct{}, len(allowed))
	for _, reliability := range allowed {
		values[reliability] = struct{}{}
	}
	for _, source := range glyph.Sources {
		if _, ok := values[source.Reliability]; ok {
			return true
		}
	}
	return false
}

func containsString(allowed []string, value string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, item := range allowed {
		if strings.EqualFold(item, value) {
			return true
		}
	}
	return false
}

func sortHits(values []domain.SearchHit, field string, direction domain.SortDirection) {
	less := func(i, j int) bool {
		left, right := values[i].Glyph, values[j].Glyph
		var compare int
		switch field {
		case "canonical":
			compare = strings.Compare(left.Canonical, right.Canonical)
		case "era":
			compare = strings.Compare(left.Era, right.Era)
		case "script":
			compare = strings.Compare(left.Script, right.Script)
		default:
			switch {
			case left.UpdatedAt.Before(right.UpdatedAt):
				compare = -1
			case left.UpdatedAt.After(right.UpdatedAt):
				compare = 1
			}
		}
		if compare == 0 {
			compare = strings.Compare(string(left.ID), string(right.ID))
		}
		if direction == domain.SortDescending {
			return compare > 0
		}
		return compare < 0
	}
	sort.SliceStable(values, less)
}

func (s *SearchService) CreateFolder(ctx context.Context, actor domain.Actor, name string) (*domain.FavoriteFolder, error) {
	folder, err := domain.NewFavoriteFolder(actor.ID, name)
	if err != nil {
		return nil, err
	}
	if err := s.repository.SaveFavoriteFolder(ctx, folder, 0); err != nil {
		return nil, err
	}
	return folder.Clone(), nil
}

func (s *SearchService) AddFavorite(ctx context.Context, actor domain.Actor, folderID, glyphID domain.ID, expected domain.Version) (*domain.FavoriteFolder, error) {
	glyph, err := s.repository.GetGlyph(ctx, glyphID)
	if err != nil {
		return nil, err
	}
	if !actor.CanAccessProject(glyph.ProjectID) {
		return nil, domain.ErrForbidden
	}
	folder, err := s.repository.GetFavoriteFolder(ctx, folderID)
	if err != nil {
		return nil, err
	}
	before := folder.Version
	if err := folder.Add(actor.ID, glyphID, expected); err != nil {
		return nil, err
	}
	if err := s.repository.SaveFavoriteFolder(ctx, folder, before); err != nil {
		return nil, err
	}
	return folder.Clone(), nil
}
