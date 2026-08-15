package rollout

import (
	"context"
	"testing"
	"time"
)

func TestEvaluatorMatchesSegmentAndAllocatesDeterministically(t *testing.T) {
	store := NewMemoryStore()
	segment := Segment{Key: "cn-beta", MatchAll: true, Conditions: []Condition{{Attribute: "country", Operator: OperatorEquals, Values: []string{"CN"}}}}
	if err := store.PutSegment(segment); err != nil {
		t.Fatal(err)
	}
	flag := Flag{
		Key:         "new-checkout",
		Enabled:     true,
		Version:     1,
		Variations:  []Variation{{Key: "on", Value: "true"}, {Key: "off", Value: "false"}},
		Allocation:  []Allocation{{Variation: "on", Weight: 5000}, {Variation: "off", Weight: 5000}},
		SegmentKeys: []string{"cn-beta"},
	}
	if err := store.PutFlag(flag); err != nil {
		t.Fatal(err)
	}
	recorder := &MemoryRecorder{}
	evaluator, err := NewEvaluator(store, recorder, func() time.Time { return time.Unix(100, 0) })
	if err != nil {
		t.Fatal(err)
	}
	user := User{ID: "user-42", Attributes: map[string]string{"country": "CN"}}
	first, err := evaluator.Evaluate(context.Background(), flag.Key, user)
	if err != nil {
		t.Fatal(err)
	}
	second, err := evaluator.Evaluate(context.Background(), flag.Key, user)
	if err != nil {
		t.Fatal(err)
	}
	if first.Variation.Key == "" || first.Variation != second.Variation {
		t.Fatalf("allocation was not stable: first=%+v second=%+v", first, second)
	}
	if len(recorder.Events()) != 2 {
		t.Fatalf("expected two audit events, got %d", len(recorder.Events()))
	}
}

func TestEvaluatorRejectsMissingReferencedSegment(t *testing.T) {
	store := NewMemoryStore()
	flag := Flag{Key: "search", Enabled: true, Version: 1, Variations: []Variation{{Key: "on"}}, Allocation: []Allocation{{Variation: "on", Weight: 10000}}, SegmentKeys: []string{"missing"}}
	if err := store.PutFlag(flag); err != nil {
		t.Fatal(err)
	}
	evaluator, err := NewEvaluator(store, nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := evaluator.Evaluate(context.Background(), flag.Key, User{ID: "one"}); err == nil {
		t.Fatal("expected missing segment error")
	}
}
