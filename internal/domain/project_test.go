package domain

import (
	"errors"
	"testing"
	"time"
)

func TestResearchProjectMembershipAndTaskWorkflow(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	project, err := NewResearchProject("殷墟卜辞释读", "项目协作", "usr_owner", VisibilityTeam, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := project.AddMember(Actor{ID: "usr_other", Role: RoleResearcher}, "usr_expert", project.Version, now); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-owner should not add member: %v", err)
	}
	if err := project.AddMember(Actor{ID: "usr_owner", Role: RoleResearcher}, "usr_expert", project.Version, now); err != nil {
		t.Fatal(err)
	}
	if !project.Includes("usr_expert") {
		t.Fatal("member was not added")
	}

	task, err := NewResearchTask(project.ID, "复核并列释读", "usr_expert", "usr_owner", now.Add(48*time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	expert := Actor{ID: "usr_expert", Role: RoleExpert}
	for _, state := range []TaskStatus{TaskInProgress, TaskSubmitted} {
		if err := task.Transition(expert, state, task.Version, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := task.Transition(expert, TaskDone, task.Version, now); err != nil {
		t.Fatal(err)
	}
	if task.ReminderDue(now.Add(72 * time.Hour)) {
		t.Fatal("completed task must not produce a deadline reminder")
	}
}
