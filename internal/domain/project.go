package domain

import (
	"sort"
	"strings"
	"time"
)

type ProjectVisibility string

const (
	VisibilityPrivate ProjectVisibility = "private"
	VisibilityTeam    ProjectVisibility = "team"
	VisibilityPublic  ProjectVisibility = "public"
)

type ResearchProject struct {
	ID          ID                `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	OwnerID     ID                `json:"owner_id"`
	MemberIDs   []ID              `json:"member_ids"`
	Visibility  ProjectVisibility `json:"visibility"`
	Deadline    *time.Time        `json:"deadline,omitempty"`
	Version     Version           `json:"version"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func NewResearchProject(name, description string, owner ID, visibility ProjectVisibility, deadline *time.Time, now time.Time) (*ResearchProject, error) {
	name = strings.TrimSpace(name)
	if name == "" || owner == "" {
		return nil, NewValidationError("PROJECT_INVALID", "研究项目缺少名称或负责人", "project", "name 和 owner_id 必填")
	}
	if deadline != nil && !deadline.After(now) {
		return nil, NewValidationError("PROJECT_DEADLINE_INVALID", "项目截止时间必须在未来", "deadline", "必须晚于当前时间")
	}
	return &ResearchProject{
		ID: NewID("prj"), Name: name, Description: strings.TrimSpace(description),
		OwnerID: owner, MemberIDs: []ID{owner}, Visibility: visibility,
		Deadline: deadline, Version: 1, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (p *ResearchProject) AddMember(actor Actor, member ID, expected Version, now time.Time) error {
	if actor.ID != p.OwnerID && actor.Role != RoleAdmin {
		return ErrForbidden
	}
	if p.Version != expected {
		return &ConflictError{Resource: "research project", Expected: expected, Actual: p.Version}
	}
	for _, existing := range p.MemberIDs {
		if existing == member {
			return nil
		}
	}
	p.MemberIDs = append(p.MemberIDs, member)
	sort.Slice(p.MemberIDs, func(i, j int) bool { return p.MemberIDs[i] < p.MemberIDs[j] })
	p.Version = p.Version.Next()
	p.UpdatedAt = now
	return nil
}

func (p *ResearchProject) Includes(actor ID) bool {
	for _, member := range p.MemberIDs {
		if member == actor {
			return true
		}
	}
	return false
}

type TaskStatus string

const (
	TaskOpen       TaskStatus = "open"
	TaskInProgress TaskStatus = "in_progress"
	TaskSubmitted  TaskStatus = "submitted"
	TaskDone       TaskStatus = "done"
	TaskCancelled  TaskStatus = "cancelled"
)

type ResearchTask struct {
	ID           ID         `json:"id"`
	ProjectID    ID         `json:"project_id"`
	GlyphID      *ID        `json:"glyph_id,omitempty"`
	AnnotationID *ID        `json:"annotation_id,omitempty"`
	Title        string     `json:"title"`
	AssigneeID   ID         `json:"assignee_id"`
	AssignedBy   ID         `json:"assigned_by"`
	Status       TaskStatus `json:"status"`
	DueAt        time.Time  `json:"due_at"`
	ReminderAt   time.Time  `json:"reminder_at"`
	ReminderSent bool       `json:"reminder_sent"`
	Version      Version    `json:"version"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func NewResearchTask(projectID ID, title string, assignee, assignedBy ID, dueAt time.Time, now time.Time) (*ResearchTask, error) {
	if projectID == "" || assignee == "" || assignedBy == "" || strings.TrimSpace(title) == "" {
		return nil, NewValidationError("TASK_INVALID", "研究任务信息不完整", "task", "project、title、assignee 和 assigner 必填")
	}
	if !dueAt.After(now) {
		return nil, NewValidationError("TASK_DUE_INVALID", "截止时间必须在未来", "due_at", "必须晚于当前时间")
	}
	reminder := dueAt.Add(-24 * time.Hour)
	if reminder.Before(now) {
		reminder = now
	}
	return &ResearchTask{
		ID: NewID("tsk"), ProjectID: projectID, Title: strings.TrimSpace(title),
		AssigneeID: assignee, AssignedBy: assignedBy, Status: TaskOpen,
		DueAt: dueAt, ReminderAt: reminder, Version: 1, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (t *ResearchTask) Transition(actor Actor, target TaskStatus, expected Version, now time.Time) error {
	policy := taskTransitionPolicy(t.Status, target)
	if err := policy.validateActor(t, actor); err != nil {
		return err
	}
	if err := policy.validateVersion(expected, t.Version); err != nil {
		return err
	}
	if err := policy.validateDeadline(t, now); err != nil {
		return err
	}
	t.Status = target
	t.Version = t.Version.Next()
	t.UpdatedAt = now
	if target == TaskDone || target == TaskCancelled {
		t.ReminderSent = false
		t.ReminderAt = now
	}
	return nil
}

func (t *ResearchTask) ReminderDue(now time.Time) bool {
	if t.ReminderSent {
		return false
	}
	if now.Before(t.ReminderAt) {
		return false
	}
	if t.Status == TaskOpen || t.Status == TaskInProgress || t.Status == TaskSubmitted {
		return true
	}
	return t.Status == TaskDone || t.Status == TaskCancelled
}

type transitionPolicy struct {
	from          TaskStatus
	to            TaskStatus
	assignee      bool
	assigner      bool
	administrator bool
	beforeDue     bool
}

func taskTransitionPolicy(from, to TaskStatus) transitionPolicy {
	policy := transitionPolicy{from: from, to: to, administrator: true}
	switch from {
	case TaskOpen:
		policy.assignee = to == TaskInProgress
		policy.assigner = to == TaskCancelled
		policy.beforeDue = true
	case TaskInProgress:
		policy.assignee = to == TaskSubmitted
		policy.assigner = to == TaskCancelled
		policy.beforeDue = true
	case TaskSubmitted:
		policy.assignee = to == TaskInProgress || to == TaskDone
		policy.assigner = to == TaskDone
		policy.beforeDue = false
	case TaskDone:
		policy.assignee = to == TaskInProgress
		policy.assigner = to == TaskCancelled
		policy.beforeDue = false
	case TaskCancelled:
		policy.assigner = to == TaskOpen
		policy.beforeDue = false
	}
	return policy
}

func (p transitionPolicy) validateActor(task *ResearchTask, actor Actor) error {
	allowed := actor.Role == RoleAdmin
	if p.assignee && actor.ID == task.AssigneeID {
		allowed = true
	}
	if p.assigner && actor.ID == task.AssignedBy {
		allowed = true
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func (p transitionPolicy) validateVersion(expected, actual Version) error {
	if expected != actual {
		return &ConflictError{Resource: "research task", Expected: expected, Actual: actual}
	}
	return nil
}

func (p transitionPolicy) validateDeadline(task *ResearchTask, now time.Time) error {
	if p.beforeDue && now.After(task.DueAt) {
		return NewValidationError("TASK_OVERDUE", "任务已经超过截止时间", "due_at", task.DueAt.Format(time.RFC3339))
	}
	return nil
}

func (p *ResearchProject) Clone() *ResearchProject {
	clone := *p
	clone.MemberIDs = copyIDs(p.MemberIDs)
	return &clone
}
