package xsync

import (
	"testing"
	"time"
)

func TestQueue_Simple(t *testing.T) {
	q := NewQueue[int](5)
	if q.Capacity() != 5 {
		t.Errorf("Capacity() = %d, want 5", q.Capacity())
	}
	if q.Size() != 0 {
		t.Errorf("Size() = %d, want 0", q.Size())
	}

	q.Push(1)
	q.Push(2)
	if q.Size() != 2 {
		t.Errorf("Size() = %d, want 2", q.Size())
	}

	if v := q.Pop(); v != 1 {
		t.Errorf("Pop() = %d, want 1", v)
	}
	if v := q.Pop(); v != 2 {
		t.Errorf("Pop() = %d, want 2", v)
	}
	if q.Size() != 0 {
		t.Errorf("Size() = %d, want 0", q.Size())
	}
}

func TestQueue_TryMethods(t *testing.T) {
	q := NewQueue[int](2)

	if !q.TryPush(1) {
		t.Error("TryPush(1) = false, want true")
	}
	if !q.TryPush(2) {
		t.Error("TryPush(2) = false, want true")
	}
	if q.TryPush(3) {
		t.Error("TryPush(3) = true, want false")
	}

	v, ok := q.TryPop()
	if !ok || v != 1 {
		t.Errorf("TryPop() = %d, %v, want 1, true", v, ok)
	}

	q.TryPop()
	v, ok = q.TryPop()
	if ok || v != 0 {
		t.Errorf("TryPop() = %d, %v, want 0, false", v, ok)
	}
}

func TestQueue_WithTimeout(t *testing.T) {
	q := NewQueue[int](1)
	q.Push(1)

	start := time.Now()
	ok := q.PushWithTimeout(2, 50*time.Millisecond)
	elapsed := time.Since(start)

	if ok {
		t.Error("PushWithTimeout() = true, want false")
	}
	if elapsed < 50*time.Millisecond {
		t.Errorf("elapsed = %v, want at least 50ms", elapsed)
	}

	q.Pop()
	start = time.Now()
	v, ok := q.PopWithTimeout(50 * time.Millisecond)
	elapsed = time.Since(start)

	if ok {
		t.Error("PopWithTimeout() = true, want false")
	}
	if v != 0 {
		t.Errorf("PopWithTimeout() value = %d, want 0", v)
	}
	if elapsed < 50*time.Millisecond {
		t.Errorf("elapsed = %v, want at least 50ms", elapsed)
	}
}
