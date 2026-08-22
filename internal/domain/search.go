package domain

import (
	"fmt"
	"strings"
)

type SortDirection string

const (
	SortAscending  SortDirection = "asc"
	SortDescending SortDirection = "desc"
)

type PageRequest struct {
	Page      int           `json:"page"`
	PageSize  int           `json:"page_size"`
	SortBy    string        `json:"sort_by"`
	Direction SortDirection `json:"direction"`
}

func (p PageRequest) Normalize(allowedSort map[string]struct{}) (PageRequest, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
	if p.SortBy == "" {
		p.SortBy = "updated_at"
	}
	if _, ok := allowedSort[p.SortBy]; !ok {
		return PageRequest{}, NewValidationError("SORT_NOT_ALLOWED", "排序字段不在白名单", "sort_by", p.SortBy)
	}
	if p.Direction == "" {
		p.Direction = SortDescending
	}
	if p.Direction != SortAscending && p.Direction != SortDescending {
		return PageRequest{}, NewValidationError("SORT_DIRECTION_INVALID", "排序方向无效", "direction", string(p.Direction))
	}
	return p, nil
}

func (p PageRequest) Offset() int { return (p.Page - 1) * p.PageSize }

type SearchWindow struct {
	Page           int
	PageSize       int
	CandidateCount int
	Start          int
	End            int
	Exhausted      bool
}

func NewSearchWindow(page PageRequest, candidateCount int) (SearchWindow, error) {
	if page.Page < 1 || page.PageSize < 1 {
		return SearchWindow{}, NewValidationError("SEARCH_WINDOW_INVALID", "检索分页窗口无效", "page", "page 和 page_size 必须为正数")
	}
	if candidateCount < 0 {
		return SearchWindow{}, NewValidationError("SEARCH_CANDIDATES_INVALID", "检索候选数量无效", "candidate_count", "不能小于零")
	}
	start := page.Offset()
	if start > candidateCount {
		start = candidateCount
	}
	end := start + page.PageSize
	if end > candidateCount {
		end = candidateCount
	}
	return SearchWindow{
		Page:           page.Page,
		PageSize:       page.PageSize,
		CandidateCount: candidateCount,
		Start:          start,
		End:            end,
		Exhausted:      end >= candidateCount,
	}, nil
}

func (w SearchWindow) SliceGlyphs(values []*Glyph) ([]*Glyph, error) {
	if w.Start < 0 || w.End < w.Start || w.End > len(values) {
		return nil, NewValidationError("SEARCH_WINDOW_RANGE_INVALID", "检索分页范围无效", "window", "范围超出候选集合")
	}
	result := make([]*Glyph, 0, w.End-w.Start)
	for _, value := range values[w.Start:w.End] {
		if value == nil {
			continue
		}
		result = append(result, value.Clone())
	}
	return result, nil
}

func (w SearchWindow) TotalAfterFiltering(filtered int) int {
	if filtered < 0 {
		return 0
	}
	if w.Exhausted {
		return w.Start + filtered
	}
	return w.CandidateCount
}

type GlyphSearchFilter struct {
	Query            string             `json:"query"`
	ProjectIDs       []ID               `json:"project_ids"`
	Scripts          []string           `json:"scripts"`
	Eras             []string           `json:"eras"`
	Reliabilities    []Reliability      `json:"reliabilities"`
	AnnotationStates []AnnotationStatus `json:"annotation_states"`
	OnlyFavorites    bool               `json:"only_favorites"`
}

func (f GlyphSearchFilter) Validate() error {
	if len(f.Query) > 200 {
		return NewValidationError("QUERY_TOO_LONG", "检索词过长", "query", "最多 200 个字符")
	}
	if len(f.ProjectIDs) > 50 || len(f.Scripts) > 20 || len(f.Eras) > 50 {
		return NewValidationError("FILTER_TOO_LARGE", "筛选条件过多", "filters", "请缩小筛选范围")
	}
	for _, reliability := range f.Reliabilities {
		switch reliability {
		case ReliabilityUnknown, ReliabilityLow, ReliabilityMedium, ReliabilityHigh:
		default:
			return NewValidationError("RELIABILITY_FILTER_INVALID", "来源可靠性筛选值无效", "reliabilities", string(reliability))
		}
	}
	for _, status := range f.AnnotationStates {
		switch status {
		case AnnotationDraft, AnnotationSubmitted, AnnotationReturned, AnnotationApproved, AnnotationDisputed, AnnotationArchived:
		default:
			return NewValidationError("ANNOTATION_STATE_FILTER_INVALID", "标注状态筛选值无效", "annotation_states", string(status))
		}
	}
	return nil
}

type SearchHit struct {
	Glyph         *Glyph   `json:"glyph"`
	MatchedFields []string `json:"matched_fields"`
	Favorite      bool     `json:"favorite"`
}

type SearchPage struct {
	Items      []SearchHit       `json:"items"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	Total      int               `json:"total"`
	FilterEcho GlyphSearchFilter `json:"filter_echo"`
}

type FavoriteFolder struct {
	ID       ID      `json:"id"`
	OwnerID  ID      `json:"owner_id"`
	Name     string  `json:"name"`
	GlyphIDs []ID    `json:"glyph_ids"`
	Version  Version `json:"version"`
}

func NewFavoriteFolder(owner ID, name string) (*FavoriteFolder, error) {
	name = strings.TrimSpace(name)
	if owner == "" || name == "" {
		return nil, NewValidationError("FAVORITE_FOLDER_INVALID", "收藏夹信息不完整", "folder", "owner 和 name 必填")
	}
	return &FavoriteFolder{ID: NewID("fav"), OwnerID: owner, Name: name, Version: 1}, nil
}

func (f *FavoriteFolder) Add(actor, glyphID ID, expected Version) error {
	if actor != f.OwnerID {
		return ErrForbidden
	}
	if f.Version != expected {
		return &ConflictError{Resource: "favorite folder", Expected: expected, Actual: f.Version}
	}
	for _, existing := range f.GlyphIDs {
		if existing == glyphID {
			return nil
		}
	}
	f.GlyphIDs = append(f.GlyphIDs, glyphID)
	f.Version = f.Version.Next()
	return nil
}

func (f *FavoriteFolder) Remove(actor, glyphID ID, expected Version) error {
	if actor != f.OwnerID {
		return ErrForbidden
	}
	if f.Version != expected {
		return &ConflictError{Resource: "favorite folder", Expected: expected, Actual: f.Version}
	}
	for index, existing := range f.GlyphIDs {
		if existing == glyphID {
			f.GlyphIDs = append(f.GlyphIDs[:index], f.GlyphIDs[index+1:]...)
			f.Version = f.Version.Next()
			return nil
		}
	}
	return fmt.Errorf("favorite glyph %s: %w", glyphID, ErrNotFound)
}

func (f *FavoriteFolder) Clone() *FavoriteFolder {
	clone := *f
	clone.GlyphIDs = copyIDs(f.GlyphIDs)
	return &clone
}
