package xsync

import (
	"context"
	"time"
)

type Queue[T any] struct {
	m chan T
}

func NewQueue[T any](capacity int) *Queue[T] {
	o := new(Queue[T])
	o.SetCapacity(capacity)
	return o
}

func (o *Queue[T]) SetCapacity(capacity int) {
	o.m = make(chan T, capacity)
}

func (o *Queue[T]) Capacity() int {
	return cap(o.m)
}

func (o *Queue[T]) Size() int {
	return len(o.m)
}

func (o *Queue[T]) Reset() {
	o.SetCapacity(cap(o.m))
}

func (o *Queue[T]) Chan() chan T {
	return o.m
}

func (o *Queue[T]) Push(v T) {
	o.m <- v
}

func (o *Queue[T]) Pop() T {
	return <-o.m
}

func (o *Queue[T]) TryPush(v T) (ok bool) {
	select {
	case o.m <- v:
		ok = true
	default:
	}
	return
}

func (o *Queue[T]) TryPop() (v T, ok bool) {
	select {
	case v = <-o.m:
		ok = true
	default:
	}
	return
}

func (o *Queue[T]) PushWithTimeout(v T, timeout time.Duration) (ok bool) {
	select {
	case o.m <- v:
		ok = true
	case <-time.After(timeout):
	}
	return
}

func (o *Queue[T]) PopWithTimeout(timeout time.Duration) (v T, ok bool) {
	select {
	case v = <-o.m:
		ok = true
	case <-time.After(timeout):
	}
	return
}

func (o *Queue[T]) PushWithContext(v T, ctx context.Context) (ok bool) {
	select {
	case o.m <- v:
		ok = true
	case <-ctx.Done():
	}
	return
}

func (o *Queue[T]) PopWithContext(ctx context.Context) (v T, ok bool) {
	select {
	case v = <-o.m:
		ok = true
	case <-ctx.Done():
	}
	return
}
