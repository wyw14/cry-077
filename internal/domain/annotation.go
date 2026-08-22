package domain

import (
	"fmt"
	"strings"
	"time"
)

type AnnotationType string

const (
	AnnotationShape      AnnotationType = "shape"
	AnnotationReading    AnnotationType = "reading"
	AnnotationMeaning    AnnotationType = "meaning"
	AnnotationProvenance AnnotationType = "provenance"
)

type Uncertainty string

const (
	UncertaintyCertain  Uncertainty = "certain"
	UncertaintyProbable Uncertainty = "probable"
	UncertaintyDoubtful Uncertainty = "doubtful"
	UncertaintyUnknown  Uncertainty = "unknown"
)

type AnnotationStatus string

const (
	AnnotationDraft     AnnotationStatus = "draft"
	AnnotationSubmitted AnnotationStatus = "submitted"
	AnnotationReturned  AnnotationStatus = "returned"
	AnnotationApproved  AnnotationStatus = "approved"
	AnnotationDisputed  AnnotationStatus = "disputed"
	AnnotationArchived  AnnotationStatus = "archived"
)

type EvidenceKind string

const (
	EvidenceCitation EvidenceKind = "citation"
	EvidenceImage    EvidenceKind = "image"
	EvidenceParallel EvidenceKind = "parallel"
	EvidenceCounter  EvidenceKind = "counter"
)

type Evidence struct {
	ID           ID           `json:"id"`
	Kind         EvidenceKind `json:"kind"`
	Title        string       `json:"title"`
	Reference    string       `json:"reference"`
	Excerpt      string       `json:"excerpt"`
	Reliability  Reliability  `json:"reliability"`
	AttachmentID *ID          `json:"attachment_id,omitempty"`
}

type CandidateMeaning struct {
	ID          ID          `json:"id"`
	Reading     string      `json:"reading"`
	Meaning     string      `json:"meaning"`
	Uncertainty Uncertainty `json:"uncertainty"`
	EvidenceIDs []ID        `json:"evidence_ids"`
}

type AnnotationRevision struct {
	Number       Version            `json:"number"`
	Status       AnnotationStatus   `json:"status"`
	Candidates   []CandidateMeaning `json:"candidates"`
	Evidence     []Evidence         `json:"evidence"`
	Notes        string             `json:"notes"`
	ChangedBy    ID                 `json:"changed_by"`
	ChangedAt    time.Time          `json:"changed_at"`
	ChangeReason string             `json:"change_reason"`
}

type Annotation struct {
	ID              ID                   `json:"id"`
	ProjectID       ID                   `json:"project_id"`
	GlyphID         ID                   `json:"glyph_id"`
	AnchorID        *ID                  `json:"anchor_id,omitempty"`
	Type            AnnotationType       `json:"type"`
	Status          AnnotationStatus     `json:"status"`
	AuthorID        ID                   `json:"author_id"`
	Candidates      []CandidateMeaning   `json:"candidates"`
	Evidence        []Evidence           `json:"evidence"`
	CounterEvidence []Evidence           `json:"counter_evidence"`
	Notes           string               `json:"notes"`
	ReturnReason    string               `json:"return_reason,omitempty"`
	Version         Version              `json:"version"`
	Revisions       []AnnotationRevision `json:"revisions"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

func NewAnnotation(projectID, glyphID, authorID ID, kind AnnotationType, now time.Time) (*Annotation, error) {
	if projectID == "" || glyphID == "" || authorID == "" {
		return nil, NewValidationError("ANNOTATION_INVALID", "标注归属信息不完整", "annotation", "project、glyph 和 author 必填")
	}
	switch kind {
	case AnnotationShape, AnnotationReading, AnnotationMeaning, AnnotationProvenance:
	default:
		return nil, NewValidationError("ANNOTATION_TYPE_INVALID", "标注类型无效", "type", string(kind))
	}
	a := &Annotation{
		ID: NewID("ann"), ProjectID: projectID, GlyphID: glyphID, AuthorID: authorID,
		Type: kind, Status: AnnotationDraft, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	a.capture(authorID, "create draft", now)
	return a, nil
}

func (a *Annotation) UpdateDraft(candidates []CandidateMeaning, evidence []Evidence, notes string, actor ID, expected Version, now time.Time) error {
	if a.Status != AnnotationDraft && a.Status != AnnotationReturned {
		return &StateError{Entity: "annotation", From: string(a.Status), To: string(AnnotationDraft)}
	}
	if a.AuthorID != actor {
		return ErrForbidden
	}
	if a.Version != expected {
		return &ConflictError{Resource: "annotation", Expected: expected, Actual: a.Version}
	}
	if len(candidates) == 0 {
		return NewValidationError("CANDIDATE_REQUIRED", "至少需要一个释义候选", "candidates", "不能为空")
	}
	for index := range candidates {
		if strings.TrimSpace(candidates[index].Reading) == "" || strings.TrimSpace(candidates[index].Meaning) == "" {
			return NewValidationError("CANDIDATE_INVALID", "候选释义不完整", "candidates", "reading 和 meaning 必填")
		}
		if len(candidates[index].EvidenceIDs) == 0 {
			return NewValidationError("EVIDENCE_REQUIRED", "候选释义缺少证据", "candidates.evidence_ids", "至少引用一项证据")
		}
		if candidates[index].ID == "" {
			candidates[index].ID = NewID("can")
		}
		candidates[index].EvidenceIDs = copyIDs(candidates[index].EvidenceIDs)
	}
	for index := range evidence {
		if evidence[index].ID == "" {
			evidence[index].ID = NewID("evi")
		}
	}
	a.Candidates = cloneCandidates(candidates)
	a.Evidence = append([]Evidence(nil), evidence...)
	a.Notes = strings.TrimSpace(notes)
	a.Status = AnnotationDraft
	a.ReturnReason = ""
	a.touch(actor, "update draft", now)
	return nil
}

type DraftRevisionSession struct {
	annotation     *Annotation
	actor          ID
	expected       Version
	startedStatus  AnnotationStatus
	startedReason  string
	startedVersion Version
	startedAt      time.Time
	applied        bool
	validated      bool
}

func BeginDraftRevision(annotation *Annotation, actor ID, expected Version, now time.Time) (*DraftRevisionSession, error) {
	if annotation == nil {
		return nil, NewValidationError("ANNOTATION_REQUIRED", "缺少待修改的标注", "annotation", "不能为空")
	}
	if annotation.Status != AnnotationDraft && annotation.Status != AnnotationReturned {
		return nil, &StateError{Entity: "annotation", From: string(annotation.Status), To: string(AnnotationDraft)}
	}
	if annotation.AuthorID != actor {
		return nil, ErrForbidden
	}
	if annotation.Version != expected {
		return nil, &ConflictError{Resource: "annotation", Expected: expected, Actual: annotation.Version}
	}
	return &DraftRevisionSession{
		annotation:     annotation,
		actor:          actor,
		expected:       expected,
		startedStatus:  annotation.Status,
		startedReason:  annotation.ReturnReason,
		startedVersion: annotation.Version,
		startedAt:      now,
		validated:      true,
	}, nil
}

func (s *DraftRevisionSession) Apply(candidates []CandidateMeaning, evidence []Evidence, notes string) error {
	if s == nil || !s.validated || s.annotation == nil {
		return NewValidationError("DRAFT_SESSION_INVALID", "草稿修改会话无效", "session", "必须先开始修改")
	}
	if s.applied {
		return NewValidationError("DRAFT_SESSION_APPLIED", "草稿修改已应用", "session", "不能重复应用")
	}
	if err := s.annotation.UpdateDraft(candidates, evidence, notes, s.actor, s.expected, s.startedAt); err != nil {
		return err
	}
	s.applied = true
	return nil
}

func (s *DraftRevisionSession) Finalize() error {
	if s == nil || !s.validated || s.annotation == nil || !s.applied {
		return NewValidationError("DRAFT_SESSION_INCOMPLETE", "草稿修改尚未完成", "session", "必须先应用修改")
	}
	if s.annotation.Version != s.startedVersion.Next() {
		return &ConflictError{Resource: "draft revision", Expected: s.startedVersion.Next(), Actual: s.annotation.Version}
	}
	if s.startedStatus == AnnotationReturned {
		s.annotation.Status = s.startedStatus
		s.annotation.ReturnReason = s.startedReason
	}
	return nil
}

func (a *Annotation) Submit(actor ID, expected Version, now time.Time) error {
	if a.Status != AnnotationDraft {
		return &StateError{Entity: "annotation", From: string(a.Status), To: string(AnnotationSubmitted)}
	}
	if a.AuthorID != actor {
		return ErrForbidden
	}
	if a.Version != expected {
		return &ConflictError{Resource: "annotation", Expected: expected, Actual: a.Version}
	}
	if len(a.Candidates) == 0 || len(a.Evidence) == 0 {
		return NewValidationError("ANNOTATION_INCOMPLETE", "标注缺少候选或证据", "annotation", "提交前必须补齐候选和证据")
	}
	a.Status = AnnotationSubmitted
	a.touch(actor, "submit for review", now)
	return nil
}

func (a *Annotation) Return(actor Actor, reason string, expected Version, now time.Time) error {
	if a.Status != AnnotationSubmitted && a.Status != AnnotationDisputed {
		return &StateError{Entity: "annotation", From: string(a.Status), To: string(AnnotationReturned)}
	}
	if !actor.CanReview() {
		return ErrForbidden
	}
	if a.Version != expected {
		return &ConflictError{Resource: "annotation", Expected: expected, Actual: a.Version}
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return NewValidationError("RETURN_REASON_REQUIRED", "退回必须说明理由", "reason", "不能为空")
	}
	a.Status = AnnotationReturned
	a.ReturnReason = reason
	a.touch(actor.ID, "return for revision", now)
	return nil
}

func (a *Annotation) Approve(actor Actor, acceptedCandidateIDs []ID, expected Version, now time.Time) error {
	if a.Status != AnnotationSubmitted && a.Status != AnnotationDisputed {
		return &StateError{Entity: "annotation", From: string(a.Status), To: string(AnnotationApproved)}
	}
	if !actor.CanReview() {
		return ErrForbidden
	}
	if a.Version != expected {
		return &ConflictError{Resource: "annotation", Expected: expected, Actual: a.Version}
	}
	if len(acceptedCandidateIDs) == 0 {
		return NewValidationError("APPROVED_CANDIDATE_REQUIRED", "通过时必须保留至少一个观点", "candidate_ids", "不能为空")
	}
	available := make(map[ID]struct{}, len(a.Candidates))
	for _, candidate := range a.Candidates {
		available[candidate.ID] = struct{}{}
	}
	for _, id := range acceptedCandidateIDs {
		if _, ok := available[id]; !ok {
			return fmt.Errorf("candidate %s: %w", id, ErrNotFound)
		}
	}
	// Approval changes status only. Every candidate and supporting or counter
	// evidence remains available for parallel scholarly interpretation.
	a.Status = AnnotationApproved
	a.touch(actor.ID, "approve parallel readings", now)
	return nil
}

func (a *Annotation) Dispute(actor Actor, counter Evidence, expected Version, now time.Time) error {
	if a.Status != AnnotationSubmitted && a.Status != AnnotationApproved {
		return &StateError{Entity: "annotation", From: string(a.Status), To: string(AnnotationDisputed)}
	}
	if !actor.CanReview() {
		return ErrForbidden
	}
	if a.Version != expected {
		return &ConflictError{Resource: "annotation", Expected: expected, Actual: a.Version}
	}
	if strings.TrimSpace(counter.Reference) == "" || strings.TrimSpace(counter.Excerpt) == "" {
		return NewValidationError("COUNTER_EVIDENCE_INVALID", "反证材料不完整", "counter_evidence", "reference 和 excerpt 必填")
	}
	counter.ID = NewID("evi")
	counter.Kind = EvidenceCounter
	a.CounterEvidence = append(a.CounterEvidence, counter)
	a.Status = AnnotationDisputed
	a.touch(actor.ID, "raise dispute", now)
	return nil
}

func (a *Annotation) Archive(actor Actor, expected Version, now time.Time) error {
	if a.Status != AnnotationApproved {
		return &StateError{Entity: "annotation", From: string(a.Status), To: string(AnnotationArchived)}
	}
	if actor.Role != RoleCurator && actor.Role != RoleAdmin {
		return ErrForbidden
	}
	if a.Version != expected {
		return &ConflictError{Resource: "annotation", Expected: expected, Actual: a.Version}
	}
	a.Status = AnnotationArchived
	a.touch(actor.ID, "archive approved annotation", now)
	return nil
}

func (a *Annotation) touch(actor ID, reason string, now time.Time) {
	a.Version = a.Version.Next()
	a.UpdatedAt = now
	a.capture(actor, reason, now)
}

func (a *Annotation) capture(actor ID, reason string, now time.Time) {
	a.Revisions = append(a.Revisions, AnnotationRevision{
		Number: a.Version, Status: a.Status, Candidates: cloneCandidates(a.Candidates),
		Evidence: append([]Evidence(nil), a.Evidence...), Notes: a.Notes,
		ChangedBy: actor, ChangedAt: now, ChangeReason: reason,
	})
}

func cloneCandidates(values []CandidateMeaning) []CandidateMeaning {
	result := append([]CandidateMeaning(nil), values...)
	for index := range result {
		result[index].EvidenceIDs = copyIDs(result[index].EvidenceIDs)
	}
	return result
}

func (a *Annotation) Clone() *Annotation {
	clone := *a
	clone.Candidates = cloneCandidates(a.Candidates)
	clone.Evidence = append([]Evidence(nil), a.Evidence...)
	clone.CounterEvidence = append([]Evidence(nil), a.CounterEvidence...)
	clone.Revisions = append([]AnnotationRevision(nil), a.Revisions...)
	for index := range clone.Revisions {
		clone.Revisions[index].Candidates = cloneCandidates(clone.Revisions[index].Candidates)
		clone.Revisions[index].Evidence = append([]Evidence(nil), clone.Revisions[index].Evidence...)
	}
	return &clone
}
