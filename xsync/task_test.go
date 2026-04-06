package xsync

import (
	"context"
	"testing"
	"time"
)

func TestTask_NewTask(t *testing.T) {
	t.Parallel()

	task := NewTask()
	if task.ctx == nil {
		t.Error("Context should not be nil")
	}
	if task.cancel == nil {
		t.Error("Cancel function should not be nil")
	}
	if task.wait == nil {
		t.Error("Wait channel should not be nil")
	}

	select {
	case <-task.Done():
		t.Error("New task should not be done")
	default:
		// OK
	}
}

func TestTask_NewTaskWithContext(t *testing.T) {
	t.Parallel()

	parentCtx, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	task := NewTaskWithContext(parentCtx)
	if task.ctx == nil {
		t.Error("Context should not be nil")
	}

	// Test that parent context cancellation propagates to task
	parentCancel()
	select {
	case <-task.Done():
		// OK
	case <-time.After(100 * time.Millisecond):
		t.Error("Task should be done after parent context cancellation")
	}
}

func TestTask_Context(t *testing.T) {
	t.Parallel()

	task := NewTask()
	ctx := task.Context()

	if ctx == nil {
		t.Error("Context should not be nil")
	}

	// Context should be the same as task's context
	select {
	case <-ctx.Done():
		t.Error("Context should not be done initially")
	default:
		// OK
	}

	task.Cancel()
	select {
	case <-ctx.Done():
		// OK
	case <-time.After(100 * time.Millisecond):
		t.Error("Context should be done after cancellation")
	}
}

func TestTask_Do(t *testing.T) {
	t.Parallel()

	t.Run("Do returns true when not done", func(t *testing.T) {
		t.Parallel()
		task := NewTask()

		if !task.Do() {
			t.Error("Do should return true when task is not done")
		}
	})

	t.Run("Do returns false when done", func(t *testing.T) {
		t.Parallel()
		task := NewTask()
		task.Cancel()

		// Wait a bit for cancellation to propagate
		time.Sleep(10 * time.Millisecond)

		if task.Do() {
			t.Error("Do should return false when task is done")
		}
	})
}

func TestTask_Cancel(t *testing.T) {
	t.Parallel()

	task := NewTask()

	// Initially not done
	select {
	case <-task.Done():
		t.Error("Task should not be done initially")
	default:
		// OK
	}

	task.Cancel()

	// Should be done after cancellation
	select {
	case <-task.Done():
		// OK
	case <-time.After(100 * time.Millisecond):
		t.Error("Task should be done after cancellation")
	}

	// Multiple cancellations should be safe
	task.Cancel()
	task.Cancel()
}

func TestTask_Notify(t *testing.T) {
	t.Parallel()

	t.Run("Notify closes wait channel", func(t *testing.T) {
		t.Parallel()
		task := NewTask()

		// wait channel should be open initially
		select {
		case <-task.wait:
			t.Error("Wait channel should be open initially")
		default:
			// OK
		}

		task.Notify()

		// wait channel should be closed after Notify
		select {
		case <-task.wait:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Error("Wait channel should be closed after Notify")
		}

		// Context should also be done
		select {
		case <-task.Done():
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Error("Context should be done after Notify")
		}
	})

	t.Run("Notify is idempotent", func(t *testing.T) {
		t.Parallel()
		task := NewTask()

		// Multiple calls to Notify should not panic
		task.Notify()
		task.Notify()
		task.Notify()

		// Wait channel should still be properly closed
		select {
		case <-task.wait:
			// OK
		default:
			t.Error("Wait channel should be closed after Notify")
		}
	})
}

func TestTask_Close(t *testing.T) {
	t.Parallel()

	task := NewTask()

	// Test that Close cancels and waits
	done := make(chan bool)
	go func() {
		task.Close()
		done <- true
	}()

	// Simulate some work
	go func() {
		time.Sleep(50 * time.Millisecond)
		task.Notify()
	}()

	select {
	case <-done:
		// OK - Close completed
	case <-time.After(200 * time.Millisecond):
		t.Error("Close should complete within timeout")
	}

	// Task should be done after Close
	select {
	case <-task.Done():
		// OK
	default:
		t.Error("Task should be done after Close")
	}
}

func TestTask_Wait(t *testing.T) {
	t.Parallel()

	t.Run("Wait blocks until Notify", func(t *testing.T) {
		t.Parallel()
		task := NewTask()

		waitDone := make(chan bool)
		go func() {
			task.Wait()
			waitDone <- true
		}()

		// Wait should block initially
		select {
		case <-waitDone:
			t.Error("Wait should block until Notify is called")
		case <-time.After(50 * time.Millisecond):
			// OK - still blocking
		}

		// Call Notify, Wait should complete
		task.Notify()

		select {
		case <-waitDone:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Error("Wait should complete after Notify")
		}
	})

	t.Run("Wait on already notified task", func(t *testing.T) {
		t.Parallel()
		task := NewTask()
		task.Notify()

		// Wait should return immediately
		waitDone := make(chan bool)
		go func() {
			task.Wait()
			waitDone <- true
		}()

		select {
		case <-waitDone:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Error("Wait should return immediately for already notified task")
		}
	})
}

func TestTask_Sleep(t *testing.T) {
	t.Parallel()

	t.Run("Sleep completes with true when not cancelled", func(t *testing.T) {
		t.Parallel()
		task := NewTask()

		start := time.Now()
		if !task.Sleep(50 * time.Millisecond) {
			t.Error("Sleep should return true when not cancelled")
		}

		elapsed := time.Since(start)
		if elapsed < 50*time.Millisecond {
			t.Errorf("Sleep should wait for specified duration, waited %v", elapsed)
		}
	})

	t.Run("Sleep returns false when cancelled during sleep", func(t *testing.T) {
		t.Parallel()
		task := NewTask()

		result := make(chan bool)
		go func() {
			result <- task.Sleep(200 * time.Millisecond)
		}()

		// Cancel after a short delay
		time.Sleep(50 * time.Millisecond)
		task.Cancel()

		select {
		case r := <-result:
			if r {
				t.Error("Sleep should return false when cancelled")
			}
		case <-time.After(300 * time.Millisecond):
			t.Error("Sleep should return within timeout")
		}
	})

	t.Run("Sleep returns false when already cancelled", func(t *testing.T) {
		t.Parallel()
		task := NewTask()
		task.Cancel()

		// Wait a bit for cancellation to propagate
		time.Sleep(10 * time.Millisecond)

		start := time.Now()
		if task.Sleep(100 * time.Millisecond) {
			t.Error("Sleep should return false when already cancelled")
		}

		elapsed := time.Since(start)
		if elapsed >= 100*time.Millisecond {
			t.Error("Sleep should return immediately when already cancelled")
		}
	})
}

func TestTask_RaceConditions(t *testing.T) {
	t.Parallel()

	// Test for race conditions
	for i := 0; i < 100; i++ {
		task := NewTask()

		go func() {
			task.Do()
			task.Cancel()
		}()

		go func() {
			task.Notify()
			task.Wait()
		}()

		go func() {
			<-task.Done()
			task.Sleep(1 * time.Millisecond)
		}()

		// Give goroutines time to execute
		time.Sleep(1 * time.Millisecond)
	}
}

func TestTask_ContextHierarchy(t *testing.T) {
	t.Parallel()

	t.Run("Task respects parent context cancellation", func(t *testing.T) {
		t.Parallel()
		parentCtx, parentCancel := context.WithCancel(context.Background())
		task := NewTaskWithContext(parentCtx)

		// Cancel parent context
		parentCancel()

		// Task should be done
		select {
		case <-task.Done():
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Error("Task should be done when parent context is cancelled")
		}
	})

	t.Run("Task cancellation doesn't affect parent", func(t *testing.T) {
		t.Parallel()
		parentCtx, _ := context.WithCancel(context.Background())
		task := NewTaskWithContext(parentCtx)

		// Cancel task
		task.Cancel()

		// Parent context should still be active
		select {
		case <-parentCtx.Done():
			t.Error("Parent context should not be done when task is cancelled")
		default:
			// OK
		}
	})
}
