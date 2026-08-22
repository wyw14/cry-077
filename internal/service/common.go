package service

import (
	"context"
	"time"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

func clockOrSystem(clock application.Clock) application.Clock {
	if clock == nil {
		return systemClock{}
	}
	return clock
}

func appendAudit(ctx context.Context, repository application.TxRepository, request application.RequestContext, projectID domain.ID, action, resource string, resourceID domain.ID, metadata map[string]string, now time.Time) error {
	event, err := domain.NewAuditEvent(projectID, request.Actor, action, resource, resourceID, request.RequestID, metadata, now)
	if err != nil {
		return err
	}
	return repository.AppendAudit(ctx, event)
}
