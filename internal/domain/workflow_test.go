package domain

import (
	"errors"
	"testing"
	"time"
)

func preparedAnnotation(t *testing.T) (*Annotation, CandidateMeaning, CandidateMeaning, time.Time) {
	t.Helper()
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	annotation, err := NewAnnotation("prj_oracle", "gly_zhen", "usr_author", AnnotationReading, now)
	if err != nil {
		t.Fatal(err)
	}
	one := CandidateMeaning{ID: "can_zhen", Reading: "貞", Meaning: "占问", Uncertainty: UncertaintyProbable, EvidenceIDs: []ID{"evi_same_bone"}}
	two := CandidateMeaning{ID: "can_ding", Reading: "鼎", Meaning: "旧释", Uncertainty: UncertaintyDoubtful, EvidenceIDs: []ID{"evi_old_rubbing"}}
	evidence := []Evidence{
		{ID: "evi_same_bone", Kind: EvidenceParallel, Title: "同版辞例", Reference: "合集 6057", Excerpt: "同版三例", Reliability: ReliabilityHigh},
		{ID: "evi_old_rubbing", Kind: EvidenceCitation, Title: "旧拓", Reference: "摹本 1936-14", Excerpt: "残笔轮廓", Reliability: ReliabilityMedium},
	}
	if err := annotation.UpdateDraft([]CandidateMeaning{one, two}, evidence, "保留两个候选", "usr_author", annotation.Version, now); err != nil {
		t.Fatal(err)
	}
	return annotation, one, two, now
}

func TestAnnotationReviewStateMachinePreservesCandidates(t *testing.T) {
	annotation, one, _, now := preparedAnnotation(t)
	if err := annotation.Submit("usr_author", annotation.Version, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	expert := Actor{ID: "usr_expert", Role: RoleExpert, ProjectIDs: []ID{"prj_oracle"}}
	if err := annotation.Approve(expert, []ID{one.ID}, annotation.Version, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if annotation.Status != AnnotationApproved || len(annotation.Candidates) != 2 || len(annotation.Evidence) != 2 {
		t.Fatalf("approval should retain all scholarly positions: %+v", annotation)
	}
	counter := Evidence{Reference: "英藏 124", Excerpt: "下部近鼎足", Reliability: ReliabilityMedium}
	if err := annotation.Dispute(expert, counter, annotation.Version, now.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if annotation.Status != AnnotationDisputed || len(annotation.CounterEvidence) != 1 || annotation.CounterEvidence[0].Kind != EvidenceCounter {
		t.Fatalf("counter evidence was not retained: %+v", annotation.CounterEvidence)
	}
	if err := annotation.Archive(Actor{ID: "usr_curator", Role: RoleCurator}, annotation.Version, now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("disputed annotation must not archive directly, got %v", err)
	}
}

func TestAdjudicationPreservesEveryViewpoint(t *testing.T) {
	annotation, one, two, now := preparedAnnotation(t)
	if err := annotation.Submit("usr_author", annotation.Version, now); err != nil {
		t.Fatal(err)
	}
	expert := Actor{ID: "usr_expert", Role: RoleExpert, ProjectIDs: []ID{"prj_oracle"}}
	if err := annotation.Dispute(expert, Evidence{Reference: "旧拓", Excerpt: "残笔", Reliability: ReliabilityMedium}, annotation.Version, now); err != nil {
		t.Fatal(err)
	}
	adjudication, err := NewAdjudication(annotation.ID, []ID{"opi_1", "opi_2"}, now)
	if err != nil {
		t.Fatal(err)
	}
	arbiter := Actor{ID: "usr_arbiter", Role: RoleArbiter, ProjectIDs: []ID{"prj_oracle"}}
	if err := adjudication.Decide(arbiter, annotation, []ID{one.ID}, "主释采用貞，旧释作为并列观点保留", adjudication.Version, now); err != nil {
		t.Fatal(err)
	}
	if len(adjudication.PreservedCandidateIDs) != 2 || adjudication.PreservedCandidateIDs[0] != one.ID || adjudication.PreservedCandidateIDs[1] != two.ID {
		t.Fatalf("adjudication lost viewpoints: %+v", adjudication.PreservedCandidateIDs)
	}
}

func TestSnapshotComparisonReportsCandidateAndEvidenceChanges(t *testing.T) {
	annotation, one, two, now := preparedAnnotation(t)
	from, err := CaptureAnnotationSnapshot(annotation, "usr_author", now)
	if err != nil {
		t.Fatal(err)
	}
	annotation.Candidates[0].Meaning = "贞问"
	annotation.Candidates = annotation.Candidates[:1]
	annotation.Candidates = append(annotation.Candidates, CandidateMeaning{ID: "can_ask", Reading: "问", Meaning: "问询", Uncertainty: UncertaintyUnknown, EvidenceIDs: []ID{"evi_new"}})
	annotation.Evidence = []Evidence{{ID: "evi_new", Kind: EvidenceParallel, Reference: "花东 37"}}
	annotation.Version = annotation.Version.Next()
	to, err := CaptureAnnotationSnapshot(annotation, "usr_author", now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	comparison, err := CompareSnapshots(from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(comparison.Changes) != 3 || len(comparison.EvidenceAdded) != 1 || len(comparison.EvidenceRemoved) != 2 {
		t.Fatalf("unexpected comparison: %+v", comparison)
	}
	if comparison.Changes[0].CandidateID != "can_ask" || comparison.Changes[1].CandidateID != two.ID || comparison.Changes[2].CandidateID != one.ID {
		t.Fatalf("changes should be stable by candidate id: %+v", comparison.Changes)
	}
}
