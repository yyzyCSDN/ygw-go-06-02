package rollout

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"
)

// putValidFlag stores an enabled flag with two variations split 50/50 and
// returns the key, so tests have a known-good baseline to mutate. The flag
// references the "cn-beta" segment, which is also stored so evaluation can
// resolve the audience.
func putValidFlag(t *testing.T, store *MemoryStore) Flag {
	t.Helper()
	segment := Segment{
		Key:      "cn-beta",
		MatchAll: true,
		Conditions: []Condition{
			{Attribute: "country", Operator: OperatorEquals, Values: []string{"CN"}},
		},
	}
	if err := store.PutSegment(segment); err != nil {
		t.Fatalf("put segment: %v", err)
	}
	flag := Flag{
		Key:         "checkout-v2",
		Enabled:     true,
		Version:     1,
		Variations:  []Variation{{Key: "on", Value: "true"}, {Key: "off", Value: "false"}},
		Allocation:  []Allocation{{Variation: "on", Weight: 5000}, {Variation: "off", Weight: 5000}},
		SegmentKeys: []string{"cn-beta"},
		Window:      &Window{StartsAt: time.Unix(0, 0), EndsAt: time.Unix(1<<62, 0)},
	}
	if err := store.PutFlag(flag); err != nil {
		t.Fatalf("put flag: %v", err)
	}
	return flag
}

// TestStoreFlagReadIsIndependent is the regression test for the data-tampering
// bug: a caller that reads a flag back from the store must be free to edit the
// returned result (the preview tool adjusts traffic weights) without leaking
// those mutations into the stored flag, its variations, or its audience
// references. Before the fix, MemoryStore.Flag returned a shallow copy whose
// slice and pointer fields aliased the stored flag, so editing allocation
// weights rewrote the published configuration.
func TestStoreFlagReadIsIndependent(t *testing.T) {
	store := NewMemoryStore()
	original := putValidFlag(t, store)

	read, err := store.Flag(context.Background(), original.Key)
	if err != nil {
		t.Fatalf("read flag: %v", err)
	}

	// Simulate the preview tool: rewrite the traffic ratio on the returned
	// result, swap variations, drop audience references, and move the window.
	read.Allocation[0].Weight = 10000
	read.Allocation[1].Weight = 0
	read.Variations[0].Value = "tampered"
	read.Variations = append(read.Variations, Variation{Key: "extra", Value: "extra"})
	read.SegmentKeys[0] = "preview-segment"
	read.SegmentKeys = append(read.SegmentKeys, "added-segment")
	if read.Window != nil {
		read.Window.StartsAt = time.Unix(999, 0)
		read.Window.EndsAt = time.Unix(1000, 0)
	}

	// The stored flag must be untouched by the edits above.
	stored, err := store.Flag(context.Background(), original.Key)
	if err != nil {
		t.Fatalf("re-read flag: %v", err)
	}
	if stored.Allocation[0].Weight != 5000 || stored.Allocation[1].Weight != 5000 {
		t.Fatalf("stored allocation was mutated by preview edit: %+v", stored.Allocation)
	}
	if stored.Variations[0].Value != "true" || len(stored.Variations) != 2 {
		t.Fatalf("stored variations were mutated by preview edit: %+v", stored.Variations)
	}
	if len(stored.SegmentKeys) != 1 || stored.SegmentKeys[0] != "cn-beta" {
		t.Fatalf("stored segment keys were mutated by preview edit: %+v", stored.SegmentKeys)
	}
	if stored.Window == nil || stored.Window.StartsAt != original.Window.StartsAt {
		t.Fatalf("stored window was mutated by preview edit: %+v", stored.Window)
	}
}

// TestStoreSegmentReadIsIndependent guards the same property for audience
// segments: a read must not alias the stored segment's conditions.
func TestStoreSegmentReadIsIndependent(t *testing.T) {
	store := NewMemoryStore()
	segment := Segment{
		Key:      "cn-beta",
		MatchAll: true,
		Conditions: []Condition{
			{Attribute: "country", Operator: OperatorEquals, Values: []string{"CN"}},
		},
	}
	if err := store.PutSegment(segment); err != nil {
		t.Fatalf("put segment: %v", err)
	}

	read, err := store.Segment(context.Background(), segment.Key)
	if err != nil {
		t.Fatalf("read segment: %v", err)
	}
	read.Conditions[0].Values[0] = "US"
	read.Conditions = append(read.Conditions, Condition{Attribute: "plan", Operator: OperatorEquals, Values: []string{"pro"}})

	stored, err := store.Segment(context.Background(), segment.Key)
	if err != nil {
		t.Fatalf("re-read segment: %v", err)
	}
	if stored.Conditions[0].Values[0] != "CN" || len(stored.Conditions) != 1 {
		t.Fatalf("stored segment was mutated by caller edit: %+v", stored.Conditions)
	}
}

// TestPreviewDoesNotPoisonEvaluation reproduces the full reported scenario
// end to end: a preview read adjusts the traffic ratio, and a subsequent
// normal evaluation must still allocate from the published 50/50 split rather
// than the preview-only 100/0 split.
func TestPreviewDoesNotPoisonEvaluation(t *testing.T) {
	store := NewMemoryStore()
	original := putValidFlag(t, store)
	recorder := &MemoryRecorder{}
	evaluator, err := NewEvaluator(store, recorder, func() time.Time { return time.Unix(100, 0) })
	if err != nil {
		t.Fatalf("new evaluator: %v", err)
	}

	// Pick a user whose published allocation lands on "on" so the preview
	// below (100% off) would visibly disagree if it had poisoned the store.
	// Under the 50/50 split bucket < 5000 resolves to "on".
	var userID string
	for i := 0; ; i++ {
		candidate := "preview-user-" + strconv.Itoa(i)
		bucket := Bucket(original.Key, candidate)
		published, err := Allocate(original, bucket)
		if err != nil {
			t.Fatalf("compute published allocation: %v", err)
		}
		if published.Key == "on" {
			userID = candidate
			break
		}
		if i > 1000 {
			t.Fatalf("could not find a user that resolves to on under the 50/50 split")
		}
	}
	user := User{ID: userID, Attributes: map[string]string{"country": "CN"}}

	// Preview tool reads the flag and tilts traffic fully toward "off".
	preview, err := store.Flag(context.Background(), original.Key)
	if err != nil {
		t.Fatalf("preview read: %v", err)
	}
	preview.Allocation[0].Weight = 0
	preview.Allocation[1].Weight = 10000

	decision, err := evaluator.Evaluate(context.Background(), original.Key, user)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if decision.Variation.Key != "on" {
		t.Fatalf("evaluation used preview ratio instead of published config: got %q, want %q", decision.Variation.Key, "on")
	}

	// The published configuration in the store must still read 50/50.
	stored, err := store.Flag(context.Background(), original.Key)
	if err != nil {
		t.Fatalf("re-read flag: %v", err)
	}
	if stored.Allocation[0].Weight != 5000 || stored.Allocation[1].Weight != 5000 {
		t.Fatalf("published config was rewritten by preview: %+v", stored.Allocation)
	}
}

// TestStoreFlagReadIsIndependentAcrossReads ensures two independent reads do
// not share backing storage, so concurrent preview/edit sessions cannot step
// on one another.
func TestStoreFlagReadIsIndependentAcrossReads(t *testing.T) {
	store := NewMemoryStore()
	original := putValidFlag(t, store)

	first, err := store.Flag(context.Background(), original.Key)
	if err != nil {
		t.Fatalf("first read: %v", err)
	}
	first.Allocation[0].Weight = 1
	first.Variations[0].Key = "mutated"

	second, err := store.Flag(context.Background(), original.Key)
	if err != nil {
		t.Fatalf("second read: %v", err)
	}
	if second.Allocation[0].Weight == 1 || second.Variations[0].Key == "mutated" {
		t.Fatalf("reads share backing storage: second=%+v", second)
	}
}

// TestStoreFlagNotFound ensures the clone fix does not regress the not-found
// path.
func TestStoreFlagNotFound(t *testing.T) {
	store := NewMemoryStore()
	_, err := store.Flag(context.Background(), "absent")
	if !errors.Is(err, ErrFlagNotFound) {
		t.Fatalf("expected ErrFlagNotFound, got %v", err)
	}
}
