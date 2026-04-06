package xjob

import (
	"testing"
	"time"
)

func TestEvent_String(t *testing.T) {
	tests := []struct {
		name     string
		event    Event
		expected string
	}{
		{
			name:     "Cancel event",
			event:    Cancel,
			expected: "cancel",
		},
		{
			name:     "Close event",
			event:    Close,
			expected: "close",
		},
		{
			name:     "Closed event",
			event:    Closed,
			expected: "closed",
		},
		{
			name:     "Start event",
			event:    Start,
			expected: "start",
		},
		{
			name:     "Started event",
			event:    Started,
			expected: "started",
		},
		{
			name:     "Finish event",
			event:    Finish,
			expected: "finish",
		},
		{
			name:     "Finished event",
			event:    Finished,
			expected: "finished",
		},
		{
			name:     "Unknown event (zero value)",
			event:    Event(0),
			expected: "",
		},
		{
			name:     "Undefined event (value 2)",
			event:    Event(2),
			expected: "",
		},
		{
			name:     "Undefined event (value 9)",
			event:    Event(9),
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.event.String()
			if result != tt.expected {
				t.Errorf("Event(%d).String() = %q, want %q", tt.event, result, tt.expected)
			}
		})
	}
}

func TestEvent_Constants(t *testing.T) {
	if Cancel != 1 {
		t.Errorf("Cancel should be 1, got %d", Cancel)
	}
	if Close != 3 {
		t.Errorf("Close should be 3, got %d", Close)
	}
	if Closed != 4 {
		t.Errorf("Closed should be 4, got %d", Closed)
	}
	if Start != 5 {
		t.Errorf("Start should be 5, got %d", Start)
	}
	if Started != 6 {
		t.Errorf("Started should be 6, got %d", Started)
	}
	if Finish != 7 {
		t.Errorf("Finish should be 7, got %d", Finish)
	}
	if Finished != 8 {
		t.Errorf("Finished should be 8, got %d", Finished)
	}
}

func TestOnEvent_Callback(t *testing.T) {
	called := false
	var receivedEvent Event
	var receivedDuration time.Duration
	expectedEvent := Start
	expectedDuration := 5 * time.Second

	var callback OnEvent = func(e Event, d time.Duration) {
		called = true
		receivedEvent = e
		receivedDuration = d
	}

	callback(expectedEvent, expectedDuration)

	if !called {
		t.Error("OnEvent callback was not called")
	}
	if receivedEvent != expectedEvent {
		t.Errorf("Received event %d, expected %d", receivedEvent, expectedEvent)
	}
	if receivedDuration != expectedDuration {
		t.Errorf("Received duration %v, expected %v", receivedDuration, expectedDuration)
	}
}
