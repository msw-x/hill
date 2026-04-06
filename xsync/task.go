package xsync

import (
	"context"
	"sync"
	"time"
)

type Task struct {
	ctx    context.Context
	cancel context.CancelFunc
	wait   chan struct{}
	once   sync.Once
}

func NewTask() *Task {
	return NewTaskWithContext(context.Background())
}

func NewTaskWithContext(ctx context.Context) (o *Task) {
	o = new(Task)
	o.ctx, o.cancel = context.WithCancel(ctx)
	o.wait = make(chan struct{}, 1)
	return
}

func (o *Task) Context() context.Context {
	return o.ctx
}

func (o *Task) Do() bool {
	select {
	case <-o.Done():
		return false
	default:
		return true
	}
}

func (o *Task) Done() <-chan struct{} {
	return o.ctx.Done()
}

func (o *Task) Cancel() {
	o.cancel()
}

func (o *Task) Notify() {
	o.Cancel()
	o.once.Do(func() {
		close(o.wait)
	})
}

func (o *Task) Close() {
	o.Cancel()
	o.Wait()
}

func (o *Task) Wait() {
	<-o.wait
}

func (o *Task) Sleep(v time.Duration) bool {
	select {
	case <-o.Done():
		return false
	case <-time.After(v):
		return true
	}
}
