package rollout

import (
	"context"
	"testing"
)

func TestLoadedFlagAllocationIsIndependent(t *testing.T) {
	store := NewMemoryStore()
	flag := Flag{
		Key:        "dashboard",
		Enabled:    true,
		Version:    1,
		Variations: []Variation{{Key: "on"}, {Key: "off"}},
		Allocation: []Allocation{{Variation: "on", Weight: 10000}, {Variation: "off", Weight: 0}},
	}
	if err := store.PutFlag(flag); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Flag(context.Background(), flag.Key)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Allocation[0].Weight = 0
	again, err := store.Flag(context.Background(), flag.Key)
	if err != nil {
		t.Fatal(err)
	}
	if again.Allocation[0].Weight != 10000 {
		t.Fatalf("stored allocation changed: %+v", again.Allocation)
	}
}
