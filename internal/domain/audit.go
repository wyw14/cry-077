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
	if projectID == "" || actor.ID == "" || resourceID == "" || strings.TrimSpace(action) == "" || strings.TrimSpace(requestID) == "" {
		return AuditEvent{}, NewValidationError("AUDIT_INVALID", "审计事件字段不完整", "audit", "project、actor、action、resource_id 和 request_id 必填")
	}
	clean := make(map[string]string, len(metadata))
	for key, value := range metadata {
		key = strings.TrimSpace(key)
		if key == "token" || key == "password" || key == "authorization" {
			clean[key] = "[REDACTED]"
			continue
		}
		clean[key] = value
	}
	return AuditEvent{
		ID: NewID("aud"), ProjectID: projectID, ActorID: actor.ID, ActorRole: actor.Role,
		Action: strings.TrimSpace(action), Resource: strings.TrimSpace(resource), ResourceID: resourceID,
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
