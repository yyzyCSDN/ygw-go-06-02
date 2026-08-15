package rollout

import (
	"context"
	"testing"
)

func TestRejectedFlagUpdateLeavesCurrentVersion(t *testing.T) {
	store := NewMemoryStore()
	valid := Flag{
		Key:        "search",
		Enabled:    true,
		Version:    1,
		Variations: []Variation{{Key: "on"}},
		Allocation: []Allocation{{Variation: "on", Weight: 10000}},
	}
	if err := store.PutFlag(valid); err != nil {
		t.Fatal(err)
	}
	invalid := valid.Clone()
	invalid.Version = 2
	invalid.Allocation[0].Weight = 9000
	if err := store.PutFlag(invalid); err == nil {
		t.Fatal("expected invalid allocation to be rejected")
	}
	current, err := store.Flag(context.Background(), valid.Key)
	if err != nil {
		t.Fatal(err)
	}
	if current.Version != 1 || current.Allocation[0].Weight != 10000 {
		t.Fatalf("rejected update changed current flag: %+v", current)
	}
}
