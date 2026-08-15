package rollout

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCanceledRecordUnlocksRecorder(t *testing.T) {
	recorder := &MemoryRecorder{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := recorder.Record(ctx, DecisionEvent{FlagKey: "checkout"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	done := make(chan struct{})
	go func() {
		_ = recorder.Events()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("recorder remained locked")
	}
}
