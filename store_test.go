package rollout

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"
)

// flagFor builds a minimal but valid published flag under the given key and version.
func flagFor(key string, version int64) Flag {
	return Flag{
		Key:        key,
		Enabled:    true,
		Version:    version,
		Variations: []Variation{{Key: "on", Value: "true"}},
		Allocation: []Allocation{{Variation: "on", Weight: 10000}},
	}
}

// flagKeysOrHang returns the sorted flag keys or fails the test if FlagKeys
// blocks longer than the deadline. This turns a deadlock regression into a
// fast, explicit failure rather than a hung process.
func flagKeysOrHang(t *testing.T, store *MemoryStore) []string {
	t.Helper()
	done := make(chan []string, 1)
	go func() { done <- store.FlagKeys() }()
	select {
	case keys := <-done:
		return keys
	case <-time.After(2 * time.Second):
		t.Fatal("FlagKeys hung")
		return nil
	}
}

func TestFlagKeysReturnsSortedNamesAfterPublish(t *testing.T) {
	store := NewMemoryStore()
	if got := store.FlagKeys(); len(got) != 0 {
		t.Fatalf("expected no keys for empty store, got %v", got)
	}

	// Publish flags in a deliberately non-sorted order.
	for _, key := range []string{"delta", "alpha", "charlie", "bravo"} {
		if err := store.PutFlag(flagFor(key, 1)); err != nil {
			t.Fatalf("publish flag %q: %v", key, err)
		}
	}

	// The original implementation deadlocked here because FlagKeys held the
	// write lock and then re-entered it via Flag. The hang guard surfaces a
	// regression as a failure instead of a stuck process.
	keys := flagKeysOrHang(t, store)
	if !sort.StringsAreSorted(keys) {
		t.Fatalf("flag keys not sorted: %v", keys)
	}
	want := []string{"alpha", "bravo", "charlie", "delta"}
	if fmt.Sprint(keys) != fmt.Sprint(want) {
		t.Fatalf("expected %v, got %v", want, keys)
	}
}

func TestFlagKeysIsConcurrentSafeWithUpdates(t *testing.T) {
	store := NewMemoryStore()

	// Seed an initial flag so the reader exercises the non-empty path (the
	// path that used to deadlock) from the very start.
	if err := store.PutFlag(flagFor("seed", 1)); err != nil {
		t.Fatal(err)
	}

	const writers = 8
	const perWriter = 25
	const samples = 200

	var wg sync.WaitGroup

	// Each writer owns a disjoint key range, so versions never conflict across
	// writers and the only shared state is the store itself.
	wg.Add(writers)
	for w := 0; w < writers; w++ {
		go func(writerID int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				key := fmt.Sprintf("flag-%d-%d", writerID, i)
				if err := store.PutFlag(flagFor(key, int64(i+1))); err != nil {
					t.Errorf("publish flag %q: %v", key, err)
					return
				}
			}
		}(w)
	}

	// Reader keeps sampling the sorted key list while writers mutate the store.
	// Each call is hang-guarded so a deadlock regression fails the test fast,
	// and every sample must be sorted regardless of the in-flight mutation.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < samples; i++ {
			if keys := flagKeysOrHang(t, store); !sort.StringsAreSorted(keys) {
				t.Errorf("flag keys not sorted during concurrent updates: %v", keys)
			}
		}
	}()

	wg.Wait()

	// After all writers settle, the final snapshot must be fully sorted and
	// contain every published flag plus the seed (no entries lost or hung).
	final := flagKeysOrHang(t, store)
	if !sort.StringsAreSorted(final) {
		t.Fatalf("final flag keys not sorted: %v", final)
	}
	wantCount := 1 + writers*perWriter
	if len(final) != wantCount {
		t.Fatalf("expected %d keys, got %d (%v)", wantCount, len(final), final)
	}
}

// TestFlagKeysCoexistsWithEvaluation ensures the listing path does not block
// the store's other readers: Evaluate resolves flags/segments under read locks
// while FlagKeys samples the key set concurrently.
func TestFlagKeysCoexistsWithEvaluation(t *testing.T) {
	store := NewMemoryStore()
	segment := Segment{Key: "cn-beta", MatchAll: true, Conditions: []Condition{{Attribute: "country", Operator: OperatorEquals, Values: []string{"CN"}}}}
	if err := store.PutSegment(segment); err != nil {
		t.Fatal(err)
	}
	flag := flagFor("eval-flag", 1)
	flag.SegmentKeys = []string{"cn-beta"}
	if err := store.PutFlag(flag); err != nil {
		t.Fatal(err)
	}
	evaluator, err := NewEvaluator(store, &MemoryRecorder{}, func() time.Time { return time.Unix(100, 0) })
	if err != nil {
		t.Fatal(err)
	}

	const iterations = 100
	var wg sync.WaitGroup

	// Evaluators continuously resolve the flag while the listing runs. They use
	// a fresh context per call so a store that ever blocked would surface as a
	// slow run rather than a wedged test.
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			user := User{ID: fmt.Sprintf("user-%d", id), Attributes: map[string]string{"country": "CN"}}
			for i := 0; i < iterations; i++ {
				if _, err := evaluator.Evaluate(context.Background(), flag.Key, user); err != nil {
					t.Errorf("evaluate: %v", err)
					return
				}
			}
		}(i)
	}

	// Lister samples the sorted key set concurrently with evaluation.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			if keys := flagKeysOrHang(t, store); !sort.StringsAreSorted(keys) {
				t.Errorf("flag keys not sorted during evaluation: %v", keys)
			}
		}
	}()

	wg.Wait()

	keys := flagKeysOrHang(t, store)
	if len(keys) != 1 || keys[0] != "eval-flag" {
		t.Fatalf("expected [eval-flag], got %v", keys)
	}
}
