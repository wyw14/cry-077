package service

import (
	"context"
	"fmt"
	"time"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type ProjectService struct {
	repository application.Repository
	notifier   application.Notifier
	clock      application.Clock
}

func NewProjectService(repository application.Repository, notifier application.Notifier, clock application.Clock) *ProjectService {
	return &ProjectService{repository: repository, notifier: notifier, clock: clockOrSystem(clock)}
}

func (s *ProjectService) Create(ctx context.Context, request application.RequestContext, name, description string, visibility domain.ProjectVisibility, deadline *time.Time) (*domain.ResearchProject, error) {
	now := s.clock.Now()
	project, err := domain.NewResearchProject(name, description, request.Actor.ID, visibility, deadline, now)
	if err != nil {
		return nil, err
	}
	if err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		if err := tx.SaveProject(ctx, project, 0); err != nil {
			return err
		}
		return appendAudit(ctx, tx, request, project.ID, "project.created", "research_project", project.ID, nil, now)
	}); err != nil {
		return nil, err
	}
	return project.Clone(), nil
}

func (s *ProjectService) AssignTask(ctx context.Context, request application.RequestContext, command application.CreateTaskCommand) (*domain.ResearchTask, error) {
	now := s.clock.Now()
	var created *domain.ResearchTask
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		project, err := tx.GetProject(ctx, command.ProjectID)
		if err != nil {
			return err
		}
		if request.Actor.ID != project.OwnerID && request.Actor.Role != domain.RoleAdmin {
			return domain.ErrForbidden
		}
		if !project.Includes(command.AssigneeID) {
			return domain.NewValidationError("ASSIGNEE_NOT_MEMBER", "任务负责人不是项目成员", "assignee_id", command.AssigneeID.String())
		}
		task, err := domain.NewResearchTask(project.ID, command.Title, command.AssigneeID, request.Actor.ID, command.DueAt, now)
		if err != nil {
			return err
		}
		task.GlyphID, task.AnnotationID = command.GlyphID, command.AnnotationID
		if err := tx.SaveTask(ctx, task, 0); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, project.ID, "task.assigned", "research_task", task.ID, map[string]string{"assignee": task.AssigneeID.String()}, now); err != nil {
			return err
		}
		created = task
		return nil
	})
	if err != nil {
		return nil, err
	}
	if s.notifier != nil {
		_ = s.notifier.Send(ctx, application.Notification{RecipientID: created.AssigneeID, Kind: "task_assigned", Subject: "收到新的研究任务", Body: created.Title, ResourceID: created.ID, CreatedAt: now})
	}
	return created, nil
}

func (s *ProjectService) TransitionTask(ctx context.Context, request application.RequestContext, taskID domain.ID, status domain.TaskStatus, expected domain.Version) (*domain.ResearchTask, error) {
	now := s.clock.Now()
	var updated *domain.ResearchTask
	err := s.repository.WithinTx(ctx, func(tx application.TxRepository) error {
		task, err := tx.GetTask(ctx, taskID)
		if err != nil {
			return err
		}
		before := task.Version
		if err := task.Transition(request.Actor, status, expected, now); err != nil {
			return err
		}
		if err := tx.SaveTask(ctx, task, before); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, request, task.ProjectID, "task.status_changed", "research_task", task.ID, map[string]string{"status": string(status)}, now); err != nil {
			return err
		}
		updated = task
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *ProjectService) DispatchDueReminders(ctx context.Context, limit int) (int, error) {
	if s.notifier == nil {
		return 0, nil
	}
	now := s.clock.Now()
	tasks, err := s.repository.ListReminderTasks(ctx, now, limit)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, candidate := range tasks {
		if err := ctx.Err(); err != nil {
			return sent, err
		}
		before := candidate.Version
		candidate.ReminderSent = true
		candidate.Version = candidate.Version.Next()
		candidate.UpdatedAt = now
		if err := s.repository.SaveTask(ctx, candidate, before); err != nil {
			return sent, err
		}
		if err := s.notifier.Send(ctx, application.Notification{
			RecipientID: candidate.AssigneeID, Kind: "task_due", Subject: "研究任务即将截止",
			Body:       fmt.Sprintf("%s 将于 %s 截止", candidate.Title, candidate.DueAt.Format(time.RFC3339)),
			ResourceID: candidate.ID, CreatedAt: now,
		}); err != nil {
			return sent, fmt.Errorf("send task reminder: %w", err)
		}
		sent++
	}
	return sent, nil
}
