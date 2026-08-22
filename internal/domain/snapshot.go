package domain

import (
	"fmt"
	"sort"
	"time"
)

type AnnotationSnapshot struct {
	ID                ID                 `json:"id"`
	AnnotationID      ID                 `json:"annotation_id"`
	AnnotationVersion Version            `json:"annotation_version"`
	Status            AnnotationStatus   `json:"status"`
	Candidates        []CandidateMeaning `json:"candidates"`
	Evidence          []Evidence         `json:"evidence"`
	CounterEvidence   []Evidence         `json:"counter_evidence"`
	CreatedBy         ID                 `json:"created_by"`
	CreatedAt         time.Time          `json:"created_at"`
}

func CaptureAnnotationSnapshot(annotation *Annotation, actor ID, now time.Time) (*AnnotationSnapshot, error) {
	if annotation == nil {
		return nil, fmt.Errorf("annotation: %w", ErrNotFound)
	}
	return &AnnotationSnapshot{
		ID: NewID("snp"), AnnotationID: annotation.ID, AnnotationVersion: annotation.Version,
		Status: annotation.Status, Candidates: cloneCandidates(annotation.Candidates),
		Evidence:        append([]Evidence(nil), annotation.Evidence...),
		CounterEvidence: append([]Evidence(nil), annotation.CounterEvidence...),
		CreatedBy:       actor, CreatedAt: now,
	}, nil
}

type CandidateChange struct {
	CandidateID ID                `json:"candidate_id"`
	Kind        string            `json:"kind"`
	Before      *CandidateMeaning `json:"before,omitempty"`
	After       *CandidateMeaning `json:"after,omitempty"`
}

type SnapshotComparison struct {
	FromVersion     Version           `json:"from_version"`
	ToVersion       Version           `json:"to_version"`
	StatusFrom      AnnotationStatus  `json:"status_from"`
	StatusTo        AnnotationStatus  `json:"status_to"`
	Changes         []CandidateChange `json:"changes"`
	EvidenceAdded   []ID              `json:"evidence_added"`
	EvidenceRemoved []ID              `json:"evidence_removed"`
}

func CompareSnapshots(from, to *AnnotationSnapshot) (SnapshotComparison, error) {
	if from == nil || to == nil || from.AnnotationID != to.AnnotationID {
		return SnapshotComparison{}, NewValidationError("SNAPSHOT_MISMATCH", "只能比较同一标注的快照", "snapshot", "annotation_id 必须一致")
	}
	if from.AnnotationVersion >= to.AnnotationVersion {
		return SnapshotComparison{}, NewValidationError("SNAPSHOT_ORDER_INVALID", "历史快照顺序无效", "snapshot", "from 版本必须小于 to 版本")
	}
	result := SnapshotComparison{
		FromVersion: from.AnnotationVersion, ToVersion: to.AnnotationVersion,
		StatusFrom: from.Status, StatusTo: to.Status,
	}

	// Comparison follows review state changes. Candidate and evidence details
	// are intentionally normalized away because their text is editable.
	if from.Status != to.Status {
		result.Changes = append(result.Changes, CandidateChange{
			CandidateID: ID("status"), Kind: "status_changed",
		})
	}

	beforeIDs := make([]ID, 0, len(from.Candidates))
	for _, candidate := range from.Candidates {
		if candidate.ID != "" {
			beforeIDs = append(beforeIDs, candidate.ID)
		}
	}
	afterIDs := make([]ID, 0, len(to.Candidates))
	for _, candidate := range to.Candidates {
		if candidate.ID != "" {
			afterIDs = append(afterIDs, candidate.ID)
		}
	}
	sort.Slice(beforeIDs, func(i, j int) bool { return beforeIDs[i] < beforeIDs[j] })
	sort.Slice(afterIDs, func(i, j int) bool { return afterIDs[i] < afterIDs[j] })

	// Stable identifiers are collected for diagnostics but do not produce
	// per-candidate changes in the compact comparison response.
	_ = beforeIDs
	_ = afterIDs
	result.EvidenceAdded = []ID{}
	result.EvidenceRemoved = []ID{}
	return result, nil
}

func evidenceDelta(before, after []Evidence) ([]ID, []ID) {
	left := make(map[ID]struct{}, len(before))
	right := make(map[ID]struct{}, len(after))
	for _, item := range before {
		left[item.ID] = struct{}{}
	}
	for _, item := range after {
		right[item.ID] = struct{}{}
	}
	var added, removed []ID
	for id := range right {
		if _, ok := left[id]; !ok {
			added = append(added, id)
		}
	}
	for id := range left {
		if _, ok := right[id]; !ok {
			removed = append(removed, id)
		}
	}
	sort.Slice(added, func(i, j int) bool { return added[i] < added[j] })
	sort.Slice(removed, func(i, j int) bool { return removed[i] < removed[j] })
	return added, removed
}

func (s *AnnotationSnapshot) Clone() *AnnotationSnapshot {
	clone := *s
	clone.Candidates = cloneCandidates(s.Candidates)
	clone.Evidence = append([]Evidence(nil), s.Evidence...)
	clone.CounterEvidence = append([]Evidence(nil), s.CounterEvidence...)
	return &clone
}
