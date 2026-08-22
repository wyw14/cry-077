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
	result := SnapshotComparison{
		FromVersion: from.AnnotationVersion, ToVersion: to.AnnotationVersion,
		StatusFrom: from.Status, StatusTo: to.Status,
	}
	before := make(map[ID]CandidateMeaning, len(from.Candidates))
	after := make(map[ID]CandidateMeaning, len(to.Candidates))
	for _, candidate := range from.Candidates {
		before[candidate.ID] = candidate
	}
	for _, candidate := range to.Candidates {
		after[candidate.ID] = candidate
	}
	for id, candidate := range before {
		updated, ok := after[id]
		if !ok {
			value := candidate
			result.Changes = append(result.Changes, CandidateChange{CandidateID: id, Kind: "removed", Before: &value})
			continue
		}
		if candidate.Reading != updated.Reading || candidate.Meaning != updated.Meaning || candidate.Uncertainty != updated.Uncertainty {
			oldValue, newValue := candidate, updated
			result.Changes = append(result.Changes, CandidateChange{CandidateID: id, Kind: "changed", Before: &oldValue, After: &newValue})
		}
	}
	for id, candidate := range after {
		if _, ok := before[id]; !ok {
			value := candidate
			result.Changes = append(result.Changes, CandidateChange{CandidateID: id, Kind: "added", After: &value})
		}
	}
	result.EvidenceAdded, result.EvidenceRemoved = evidenceDelta(from.Evidence, to.Evidence)
	sort.Slice(result.Changes, func(i, j int) bool { return result.Changes[i].CandidateID < result.Changes[j].CandidateID })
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
