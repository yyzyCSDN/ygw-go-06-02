package rollout

import (
	"context"
	"errors"
	"testing"
	"time"
)

type blockingSegmentStore struct {
	entered chan struct{}
	flag    Flag
}

func (s *blockingSegmentStore) Flag(context.Context, string) (Flag, error) {
	return s.flag.Clone(), nil
}

func (s *blockingSegmentStore) Segment(ctx context.Context, _ string) (Segment, error) {
	close(s.entered)
	<-ctx.Done()
	return Segment{}, ctx.Err()
}

func TestEvaluateCancelsBlockedSegmentLookup(t *testing.T) {
	flag := Flag{
		Key:         "editor",
		Enabled:     true,
		Version:     1,
		Variations:  []Variation{{Key: "on"}},
		Allocation:  []Allocation{{Variation: "on", Weight: 10000}},
		SegmentKeys: []string{"authors"},
	}
	store := &blockingSegmentStore{entered: make(chan struct{}), flag: flag}
	evaluator, err := NewEvaluator(store, nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := evaluator.Evaluate(ctx, flag.Key, User{ID: "writer"})
		done <- err
	}()
	<-store.entered
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("evaluation remained blocked")
	}
}
