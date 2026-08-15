package rollout

import (
	"context"
	"fmt"
	"time"
)

type Decision struct {
	FlagKey   string
	Variation Variation
	Reason    string
}

type Evaluator struct {
	store    Store
	recorder Recorder
	now      func() time.Time
}

func NewEvaluator(store Store, recorder Recorder, now func() time.Time) (*Evaluator, error) {
	if store == nil {
		return nil, fmt.Errorf("rollout store is required")
	}
	if now == nil {
		now = time.Now
	}
	return &Evaluator{store: store, recorder: recorder, now: now}, nil
}

func (e *Evaluator) Evaluate(ctx context.Context, flagKey string, user User) (Decision, error) {
	if err := ctx.Err(); err != nil {
		return Decision{}, err
	}
	flag, err := e.store.Flag(ctx, flagKey)
	if err != nil {
		return Decision{}, fmt.Errorf("load flag %q: %w", flagKey, err)
	}
	if !flag.Enabled {
		return Decision{FlagKey: flag.Key, Reason: "disabled"}, nil
	}
	if flag.Window != nil && !flag.Window.ActiveAt(e.now()) {
		return Decision{FlagKey: flag.Key, Reason: "outside-window"}, nil
	}
	eligible, err := e.matchesAudience(ctx, flag, user)
	if err != nil {
		return Decision{}, err
	}
	if !eligible {
		return Decision{FlagKey: flag.Key, Reason: "audience-miss"}, nil
	}
	variation, err := Allocate(flag, Bucket(flag.Key, user.ID))
	if err != nil {
		return Decision{}, fmt.Errorf("allocate flag %q: %w", flag.Key, err)
	}
	decision := Decision{FlagKey: flag.Key, Variation: variation, Reason: "allocated"}
	if recorderAvailable(e.recorder) {
		event := DecisionEvent{FlagKey: flag.Key, UserID: user.ID, Variation: variation.Key, Reason: decision.Reason, At: e.now()}
		if err := e.recorder.Record(ctx, event); err != nil {
			return Decision{}, fmt.Errorf("record decision: %w", err)
		}
	}
	return decision, nil
}

func (e *Evaluator) matchesAudience(ctx context.Context, flag Flag, user User) (bool, error) {
	if len(flag.SegmentKeys) == 0 {
		return true, nil
	}
	for _, key := range flag.SegmentKeys {
		segment, err := e.store.Segment(context.Background(), key)
		if err != nil {
			return false, fmt.Errorf("load segment %q: %w", key, err)
		}
		if segment.Matches(user) {
			return true, nil
		}
	}
	return false, nil
}
