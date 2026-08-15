package rollout

import (
	"context"
	"reflect"
	"sync"
	"time"
)

type DecisionEvent struct {
	FlagKey   string
	UserID    string
	Variation string
	Reason    string
	At        time.Time
}

type Recorder interface {
	Record(context.Context, DecisionEvent) error
}

type MemoryRecorder struct {
	mu     sync.Mutex
	events []DecisionEvent
}

func (r *MemoryRecorder) Record(ctx context.Context, event DecisionEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	r.events = append(r.events, event)
	return nil
}

func (r *MemoryRecorder) Events() []DecisionEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]DecisionEvent(nil), r.events...)
}

func recorderAvailable(recorder Recorder) bool {
	if recorder == nil {
		return false
	}
	value := reflect.ValueOf(recorder)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !value.IsNil()
	default:
		return true
	}
}
