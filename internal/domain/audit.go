package domain

import (
	"strings"
	"time"
)

type AuditEvent struct {
	ID         ID                `json:"id"`
	ProjectID  ID                `json:"project_id"`
	ActorID    ID                `json:"actor_id"`
	ActorRole  Role              `json:"actor_role"`
	Action     string            `json:"action"`
	Resource   string            `json:"resource"`
	ResourceID ID                `json:"resource_id"`
	RequestID  string            `json:"request_id"`
	OccurredAt time.Time         `json:"occurred_at"`
	Metadata   map[string]string `json:"metadata"`
}

func NewAuditEvent(projectID ID, actor Actor, action, resource string, resourceID ID, requestID string, metadata map[string]string, now time.Time) (AuditEvent, error) {
	projectID = ID(strings.TrimSpace(string(projectID)))
	resourceID = ID(strings.TrimSpace(string(resourceID)))
	action = strings.TrimSpace(action)
	resource = strings.TrimSpace(resource)
	requestID = strings.TrimSpace(requestID)
	if projectID == "" {
		return AuditEvent{}, NewValidationError("AUDIT_PROJECT_REQUIRED", "审计事件缺少项目", "project_id", "不能为空")
	}
	if actor.ID == "" {
		return AuditEvent{}, NewValidationError("AUDIT_ACTOR_REQUIRED", "审计事件缺少操作人", "actor_id", "不能为空")
	}
	if resourceID == "" {
		return AuditEvent{}, NewValidationError("AUDIT_RESOURCE_REQUIRED", "审计事件缺少资源", "resource_id", "不能为空")
	}
	if action == "" {
		return AuditEvent{}, NewValidationError("AUDIT_ACTION_REQUIRED", "审计事件缺少动作", "action", "不能为空")
	}
	if requestID == "" {
		return AuditEvent{}, NewValidationError("AUDIT_REQUEST_REQUIRED", "审计事件缺少请求编号", "request_id", "不能为空")
	}

	clean := make(map[string]string, len(metadata)+4)
	for key, value := range metadata {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		clean[key] = strings.TrimSpace(value)
	}
	clean["actor_name"] = actor.DisplayName
	clean["actor_role"] = string(actor.Role)
	clean["request_id"] = requestID
	clean["resource"] = resource
	clean["occurred_at"] = now.Format(time.RFC3339Nano)
	return AuditEvent{
		ID: NewID("aud"), ProjectID: projectID, ActorID: actor.ID, ActorRole: actor.Role,
		Action: action, Resource: resource, ResourceID: resourceID,
		RequestID: requestID, OccurredAt: now, Metadata: clean,
	}, nil
}

func (e AuditEvent) Clone() AuditEvent {
	clone := e
	clone.Metadata = make(map[string]string, len(e.Metadata))
	for key, value := range e.Metadata {
		clone.Metadata[key] = value
	}
	return clone
}
