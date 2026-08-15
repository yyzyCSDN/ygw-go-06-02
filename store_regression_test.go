package rollout

import (
	"testing"
	"time"
)

func TestFlagKeysReturnsPublishedFlags(t *testing.T) {
	store := NewMemoryStore()
	if err := store.PutFlag(Flag{Key: "checkout", Version: 1}); err != nil {
		t.Fatal(err)
	}
	done := make(chan []string, 1)
	go func() { done <- store.FlagKeys() }()
	select {
	case keys := <-done:
		if len(keys) != 1 || keys[0] != "checkout" {
			t.Fatalf("unexpected keys: %v", keys)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("FlagKeys did not return")
	}
}
