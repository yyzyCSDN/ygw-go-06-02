package rollout

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestServiceHonorsActivationWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	service, err := NewService(nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	flag := Flag{
		Key:        "billing-ui",
		Enabled:    true,
		Version:    1,
		Variations: []Variation{{Key: "new"}},
		Allocation: []Allocation{{Variation: "new", Weight: 10000}},
		Window:     &Window{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)},
	}
	if err := service.Import(Config{Flags: []Flag{flag}}); err != nil {
		t.Fatal(err)
	}
	decision, err := service.Evaluate(context.Background(), flag.Key, User{ID: "customer"})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Reason != "outside-window" {
		t.Fatalf("unexpected decision: %+v", decision)
	}
}

func TestFlagVersionMustAdvance(t *testing.T) {
	store := NewMemoryStore()
	flag := Flag{Key: "reports", Version: 2}
	if err := store.PutFlag(flag); err != nil {
		t.Fatal(err)
	}
	if err := store.PutFlag(flag); !errors.Is(err, ErrVersionNotAdvanced) {
		t.Fatalf("expected version error, got %v", err)
	}
}
