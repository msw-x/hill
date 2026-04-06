package xjob

import (
	"context"
	"time"

	"github.com/msw-x/hill/xsafe"
	"github.com/msw-x/hill/xsync"
	"github.com/msw-x/hill/xtime"
)

type Job struct {
	safe     xsafe.Safe
	task     *xsync.Task
	onEvent  OnEvent
	onStart  func()
	onFinish func()
}

func New() *Job {
	o := new(Job)
	o.safe = xsafe.New()
	o.task = xsync.NewTask()
	return o
}

func (o *Job) OnRecover(f func()) *Job {
	o.safe.Recover = f
	return o
}

func (o *Job) OnEvent(f func(Event, time.Duration)) *Job {
	o.onEvent = f
	return o
}

func (o *Job) OnStart(f func()) *Job {
	o.onStart = f
	return o
}

func (o *Job) OnFinish(f func()) *Job {
	o.onFinish = f
	return o
}

func (o *Job) Do() bool {
	return o.task.Do()
}

func (o *Job) Done() <-chan struct{} {
	return o.task.Done()
}

func (o *Job) Cancel() {
	o.event(Cancel, 0)
	o.task.Cancel()
}

func (o *Job) Close() {
	o.call(Close, o.task.Close)
}

func (o *Job) Wait() {
	o.task.Wait()
}

func (o *Job) Sleep(v time.Duration) bool {
	return o.task.Sleep(v)
}

func (o *Job) Run(f func()) *Job {
	o.safe.Go(func() {
		defer o.task.Notify()
		if o.Do() {
			o.start()
		}
		if o.Do() {
			defer o.finish()
			f()
		}
	})
	return o
}

func (o *Job) Loop(f func()) *Job {
	o.Run(func() {
		for o.Do() {
			f()
		}
	})
	return o
}

func (o *Job) Ticks(f func(), interval time.Duration) *Job {
	o.Run(func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for o.Do() {
			f()
			select {
			case <-ticker.C:
			case <-o.task.Done():
			}
		}
	})
	return o
}

func (o *Job) Clocks(f func(), interval time.Duration) *Job {
	o.Loop(func() {
		deadline := xtime.Ceil(time.Now(), interval)
		ctx, cancel := context.WithDeadline(o.task.Context(), deadline)
		defer cancel()
		select {
		case <-ctx.Done():
			f()
		case <-o.task.Done():
		}
		o.Sleep(time.Millisecond)
	})
	return o
}

func (o *Job) Repeat(f func(), interval time.Duration) *Job {
	o.Loop(func() {
		f()
		o.Sleep(interval)
	})
	return o
}

func (o *Job) start() {
	o.call(Start, o.onStart)
}

func (o *Job) finish() {
	o.call(Finish, o.onFinish)
}

func (o *Job) event(e Event, v time.Duration) {
	if o.onEvent != nil {
		o.onEvent(e, v)
	}
}

func (o *Job) call(e Event, f func()) {
	h := xtime.NewChrono()
	if f != nil {
		o.event(e, 0)
		f()
	}
	e++
	defer func() {
		if f == nil {
			o.event(e, 0)
		} else {
			o.event(e, h.Time())
		}
	}()
}
