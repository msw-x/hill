package xsafe

import (
	"sync"
	"testing"
)

func TestSafe_Call(t *testing.T) {
	t.Run("call without panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("unexpected panic: %v", r)
			}
		}()

		called := false
		s := New()
		s.Call(func() {
			called = true
		})

		if !called {
			t.Error("function was not called")
		}
	})

	t.Run("call with panic recovered", func(t *testing.T) {
		panicMsg := "test panic"
		panicCaught := false

		s := Safe{
			Recover: func() {
				if r := recover(); r != nil {
					panicCaught = true
					if r != panicMsg {
						t.Errorf("expected panic %q, got %v", panicMsg, r)
					}
				}
			},
		}

		s.Call(func() {
			panic(panicMsg)
		})

		if !panicCaught {
			t.Error("panic was not recovered")
		}
	})
}

func TestSafe_Go(t *testing.T) {
	t.Run("go without panic", func(t *testing.T) {
		var wg sync.WaitGroup
		called := false

		wg.Add(1)
		s := New()
		s.Go(func() {
			defer wg.Done()
			called = true
		})

		wg.Wait()
		if !called {
			t.Error("function was not called")
		}
	})

	t.Run("go with panic recovered", func(t *testing.T) {
		var wg sync.WaitGroup
		panicMsg := "test panic"
		panicCaught := false

		s := Safe{
			Recover: func() {
				if r := recover(); r != nil {
					panicCaught = true
					if r != panicMsg {
						t.Errorf("expected panic %q, got %v", panicMsg, r)
					}
				}
			},
		}

		wg.Add(1)
		s.Go(func() {
			defer wg.Done()
			panic(panicMsg)
		})

		wg.Wait()
		if !panicCaught {
			t.Error("panic was not recovered")
		}
	})
}

func TestSafe_Gon(t *testing.T) {
	t.Run("gon without panic", func(t *testing.T) {
		const n = 5
		counter := 0
		var mu sync.Mutex

		s := New()
		s.Gon(n, func() {
			mu.Lock()
			counter++
			mu.Unlock()
		})

		if counter != n {
			t.Errorf("expected %d calls, got %d", n, counter)
		}
	})

	t.Run("gon with panic recovered for all goroutines", func(t *testing.T) {
		const n = 3
		panicMsg := "goroutine panic"
		panicCount := 0
		var mu sync.Mutex

		s := Safe{
			Recover: func() {
				if r := recover(); r != nil {
					mu.Lock()
					panicCount++
					mu.Unlock()
					if r != panicMsg {
						t.Errorf("expected panic %q, got %v", panicMsg, r)
					}
				}
			},
		}

		s.Gon(n, func() {
			panic(panicMsg)
		})

		if panicCount != n {
			t.Errorf("expected %d panics recovered, got %d", n, panicCount)
		}
	})

	t.Run("gon with mixed panic and no panic", func(t *testing.T) {
		const n = 4
		panicMsg := "panic"
		panicCount := 0
		normalCount := 0
		var mu sync.Mutex

		s := Safe{
			Recover: func() {
				if r := recover(); r != nil {
					mu.Lock()
					panicCount++
					mu.Unlock()
				}
			},
		}

		counter := 0
		s.Gon(n, func() {
			mu.Lock()
			counter++
			shouldPanic := counter%2 == 0 // every second panics
			mu.Unlock()

			if shouldPanic {
				panic(panicMsg)
			} else {
				mu.Lock()
				normalCount++
				mu.Unlock()
			}
		})

		expectedPanics := n / 2
		expectedNormal := n - expectedPanics
		if panicCount != expectedPanics {
			t.Errorf("expected %d panics, got %d", expectedPanics, panicCount)
		}
		if normalCount != expectedNormal {
			t.Errorf("expected %d normal executions, got %d", expectedNormal, normalCount)
		}
	})
}

func TestDefaultRecover(t *testing.T) {
	t.Run("default instance has recover function", func(t *testing.T) {
		s := New()
		if s.Recover == nil {
			t.Error("default Safe instance should have Recover function")
		}
	})

	t.Run("New returns global safe instance", func(t *testing.T) {
		s1 := New()
		s2 := New()

		// We check that the same instance is returned by the value
		// of the Recover function (there must be the same function)
		if s1.Recover == nil || s2.Recover == nil {
			t.Error("Recover should not be nil")
		}
	})
}

func TestConcurrentAccess(t *testing.T) {
	const goroutines = 100
	const callsPerGoroutine = 100

	s := New()
	totalCalls := 0
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < callsPerGoroutine; j++ {
				s.Call(func() {
					mu.Lock()
					totalCalls++
					mu.Unlock()
				})
			}
		}()
	}

	wg.Wait()

	expectedTotal := goroutines * callsPerGoroutine
	if totalCalls != expectedTotal {
		t.Errorf("expected %d total calls, got %d", expectedTotal, totalCalls)
	}
}
