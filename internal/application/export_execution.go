package application

import (
	"context"
	"fmt"
	"time"

	"github.com/wyw14/cry-077/internal/domain"
)

type ExportExecutionState string

const (
	ExportExecutionQueued   ExportExecutionState = "queued"
	ExportExecutionRunning  ExportExecutionState = "running"
	ExportExecutionEncoding ExportExecutionState = "encoding"
	ExportExecutionStoring  ExportExecutionState = "storing"
	ExportExecutionFinished ExportExecutionState = "finished"
	ExportExecutionFailed   ExportExecutionState = "failed"
)

type ExportExecution struct {
	requestID  domain.ID
	ctx        context.Context
	state      ExportExecutionState
	startedAt  time.Time
	finishedAt time.Time
	failure    error
}

func NewExportExecution(ctx context.Context, requestID domain.ID, now time.Time) (*ExportExecution, error) {
	if requestID == "" {
		return nil, domain.NewValidationError("EXPORT_ID_REQUIRED", "导出执行缺少请求编号", "request_id", "不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return &ExportExecution{requestID: requestID, ctx: context.WithoutCancel(ctx), state: ExportExecutionQueued, startedAt: now}, nil
}

func (e *ExportExecution) Context() context.Context {
	if e == nil || e.ctx == nil {
		return context.Background()
	}
	return e.ctx
}

func (e *ExportExecution) Advance(next ExportExecutionState, now time.Time) error {
	if e == nil {
		return domain.NewValidationError("EXPORT_EXECUTION_REQUIRED", "导出执行会话不存在", "execution", "不能为空")
	}
	allowed := map[ExportExecutionState]map[ExportExecutionState]bool{
		ExportExecutionQueued:   {ExportExecutionRunning: true, ExportExecutionFailed: true},
		ExportExecutionRunning:  {ExportExecutionEncoding: true, ExportExecutionFailed: true},
		ExportExecutionEncoding: {ExportExecutionStoring: true, ExportExecutionFailed: true},
		ExportExecutionStoring:  {ExportExecutionFinished: true, ExportExecutionFailed: true},
	}
	if !allowed[e.state][next] {
		return fmt.Errorf("export execution cannot transition from %s to %s", e.state, next)
	}
	e.state = next
	if next == ExportExecutionFinished || next == ExportExecutionFailed {
		e.finishedAt = now
	}
	return nil
}

func (e *ExportExecution) Fail(err error, now time.Time) {
	if e == nil {
		return
	}
	e.failure = err
	e.state = ExportExecutionFailed
	e.finishedAt = now
}

func (e *ExportExecution) State() ExportExecutionState {
	if e == nil {
		return ExportExecutionFailed
	}
	return e.state
}

func (e *ExportExecution) Failure() error {
	if e == nil {
		return domain.NewValidationError("EXPORT_EXECUTION_REQUIRED", "导出执行会话不存在", "execution", "不能为空")
	}
	return e.failure
}
