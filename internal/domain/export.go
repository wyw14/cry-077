package domain

import (
	"strings"
	"time"
)

type ExportFormat string

const (
	ExportCSV  ExportFormat = "csv"
	ExportJSON ExportFormat = "json"
)

type ExportStatus string

const (
	ExportPending ExportStatus = "pending"
	ExportRunning ExportStatus = "running"
	ExportReady   ExportStatus = "ready"
	ExportFailed  ExportStatus = "failed"
	ExportExpired ExportStatus = "expired"
)

var AllowedExportFields = map[string]struct{}{
	"canonical": {}, "script": {}, "era": {}, "source_title": {},
	"source_shelfmark": {}, "readings": {}, "evidence": {},
	"uncertainty": {}, "annotation_status": {}, "copyright": {},
}

type ExportRequest struct {
	ID                ID           `json:"id"`
	ProjectID         ID           `json:"project_id"`
	RequestedBy       ID           `json:"requested_by"`
	Format            ExportFormat `json:"format"`
	Fields            []string     `json:"fields"`
	GlyphIDs          []ID         `json:"glyph_ids"`
	Purpose           string       `json:"purpose"`
	IncludeRestricted bool         `json:"include_restricted"`
	Status            ExportStatus `json:"status"`
	StorageKey        string       `json:"storage_key,omitempty"`
	Checksum          string       `json:"checksum,omitempty"`
	FailureCode       string       `json:"failure_code,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
	ExpiresAt         *time.Time   `json:"expires_at,omitempty"`
}

func NewExportRequest(projectID ID, actor Actor, format ExportFormat, fields []string, glyphIDs []ID, purpose string, includeRestricted bool, now time.Time) (*ExportRequest, error) {
	if !actor.CanAccessProject(projectID) {
		return nil, ErrForbidden
	}
	if format != ExportCSV && format != ExportJSON {
		return nil, NewValidationError("EXPORT_FORMAT_INVALID", "导出格式无效", "format", string(format))
	}
	if len(fields) == 0 || len(glyphIDs) == 0 {
		return nil, NewValidationError("EXPORT_SCOPE_EMPTY", "导出字段和字形范围不能为空", "export", "fields 和 glyph_ids 必填")
	}
	seen := make(map[string]struct{}, len(fields))
	clean := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if _, ok := AllowedExportFields[field]; !ok {
			return nil, NewValidationError("EXPORT_FIELD_NOT_ALLOWED", "导出字段不在白名单", "fields", field)
		}
		if _, ok := seen[field]; !ok {
			seen[field] = struct{}{}
			clean = append(clean, field)
		}
	}
	if includeRestricted && actor.Role != RoleCurator && actor.Role != RoleAdmin {
		return nil, ErrForbidden
	}
	purpose = strings.TrimSpace(purpose)
	if purpose == "" {
		return nil, NewValidationError("EXPORT_PURPOSE_REQUIRED", "受控导出必须说明用途", "purpose", "不能为空")
	}
	return &ExportRequest{
		ID: NewID("exp"), ProjectID: projectID, RequestedBy: actor.ID,
		Format: format, Fields: clean, GlyphIDs: copyIDs(glyphIDs), Purpose: purpose,
		IncludeRestricted: includeRestricted, Status: ExportPending, CreatedAt: now,
	}, nil
}

func (e *ExportRequest) Start(now time.Time) error {
	if e.Status != ExportPending {
		return &StateError{Entity: "export", From: string(e.Status), To: string(ExportRunning)}
	}
	e.Status = ExportRunning
	return nil
}

func (e *ExportRequest) Complete(storageKey, checksum string, retention time.Duration, now time.Time) error {
	if e.Status != ExportRunning {
		return &StateError{Entity: "export", From: string(e.Status), To: string(ExportReady)}
	}
	if storageKey == "" || checksum == "" {
		return NewValidationError("EXPORT_OUTPUT_INVALID", "导出结果不完整", "output", "storage_key 和 checksum 必填")
	}
	e.Status = ExportReady
	e.StorageKey = storageKey
	e.Checksum = checksum
	expires := now.Add(retention)
	e.ExpiresAt = &expires
	return nil
}

func (e *ExportRequest) Fail(code string) {
	e.Status = ExportFailed
	e.FailureCode = strings.TrimSpace(code)
}

func (e *ExportRequest) Clone() *ExportRequest {
	clone := *e
	clone.Fields = copyStrings(e.Fields)
	clone.GlyphIDs = copyIDs(e.GlyphIDs)
	return &clone
}
