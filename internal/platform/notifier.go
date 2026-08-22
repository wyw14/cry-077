package platform

import (
	"context"
	"sync"

	"github.com/wyw14/cry-077/internal/application"
)

type LocalNotifier struct {
	mu            sync.RWMutex
	notifications []application.Notification
	fail          error
}

func NewLocalNotifier() *LocalNotifier { return &LocalNotifier{} }

func (n *LocalNotifier) Send(ctx context.Context, notification application.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.fail != nil {
		return n.fail
	}
	n.notifications = append(n.notifications, notification)
	return nil
}

func (n *LocalNotifier) List() []application.Notification {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return append([]application.Notification(nil), n.notifications...)
}

func (n *LocalNotifier) SetFailure(err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.fail = err
}
