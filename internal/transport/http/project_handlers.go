package httptransport

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type createProjectInput struct {
	Name        string                   `json:"name" validate:"required,max=200"`
	Description string                   `json:"description" validate:"max=5000"`
	Visibility  domain.ProjectVisibility `json:"visibility" validate:"required,oneof=private team public"`
	Deadline    *time.Time               `json:"deadline"`
}

func (h *Handler) CreateProject(c *gin.Context) {
	var input createProjectInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	project, err := h.projects.Create(c.Request.Context(), request, input.Name, input.Description, input.Visibility, input.Deadline)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusCreated, project)
}

type assignTaskInput struct {
	GlyphID      *domain.ID `json:"glyph_id"`
	AnnotationID *domain.ID `json:"annotation_id"`
	Title        string     `json:"title" validate:"required,max=300"`
	AssigneeID   domain.ID  `json:"assignee_id" validate:"required"`
	DueAt        time.Time  `json:"due_at" validate:"required"`
}

func (h *Handler) AssignTask(c *gin.Context) {
	var input assignTaskInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	task, err := h.projects.AssignTask(c.Request.Context(), request, application.CreateTaskCommand{ProjectID: domain.ID(c.Param("id")), GlyphID: input.GlyphID, AnnotationID: input.AnnotationID, Title: input.Title, AssigneeID: input.AssigneeID, DueAt: input.DueAt})
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusCreated, task)
}

type transitionTaskInput struct {
	Status  domain.TaskStatus `json:"status" validate:"required,oneof=open in_progress submitted done cancelled"`
	Version domain.Version    `json:"version" validate:"required,min=1"`
}

func (h *Handler) TransitionTask(c *gin.Context) {
	var input transitionTaskInput
	if !h.bind(c, &input) {
		return
	}
	request, _ := requestContext(c)
	task, err := h.projects.TransitionTask(c.Request.Context(), request, domain.ID(c.Param("id")), input.Status, input.Version)
	if err != nil {
		h.writeError(c, err)
		return
	}
	writeData(c, http.StatusOK, task)
}
