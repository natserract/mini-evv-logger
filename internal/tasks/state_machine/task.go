package statemachine

import "fmt"

// Task states
const (
	StateNotStarted = "not_started"
	StateInProgress = "in_progress"
	StateCompleted  = "completed"
	StateCancelled  = "cancelled"
)

const (
	// TaskEventStart indicates the commencement of a task, changing its state to "in_progress."
	TaskEventStart = "start"

	// TaskEventComplete indicates that a task has been finished and marked as completed.
	TaskEventComplete = "complete"

	// TaskEventCancel is used to mark a task as cancelled, indicating it will not be completed.
	TaskEventCancel = "cancel"
)

// Task structure holds the current state of a task
type Task struct {
	State string
}

// TransitionCallback Callback function type
type TransitionCallback func(task *Task, fromState, toState string) error

// TaskEventMap defines valid state transitions
var TaskEventMap = map[string]map[string]string{
	StateNotStarted: {
		TaskEventStart:  StateInProgress,
		TaskEventCancel: StateCancelled,
	},
	StateInProgress: {
		TaskEventComplete: StateCompleted,
		TaskEventCancel:   StateCancelled,
	},
	// If the current task is already completed, it is still possible to cancel it
	// as long as the schedule/occurrence is in progress.
	// Note: Only two state transitions are allowed: completed → canceled, canceled → completed.
	StateCompleted: {
		TaskEventCancel: StateCancelled,
	},
	StateCancelled: {
		TaskEventComplete: StateCompleted,
	},
}

// TransitionTo processes an event, validating the transition and invoking a callback
func (t *Task) TransitionTo(event string, callback TransitionCallback) error {
	if targetState, ok := TaskEventMap[t.State][event]; ok {
		oldState := t.State
		t.State = targetState
		if err := callback(t, oldState, targetState); err != nil {
			// Optionally roll back the state change if callback fails
			t.State = oldState
			return err
		}
		return nil
	}
	return fmt.Errorf("invalid event %s for state %s", event, t.State)
}
