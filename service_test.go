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

func TestPutFlagRejectedUpdateDoesNotPolluteStore(t *testing.T) {
	store := NewMemoryStore()
	v1 := Flag{
		Key:        "checkout",
		Enabled:    true,
		Version:    1,
		Variations: []Variation{{Key: "on", Value: "true"}, {Key: "off", Value: "false"}},
		Allocation: []Allocation{{Variation: "on", Weight: 10000}},
	}
	if err := store.PutFlag(v1); err != nil {
		t.Fatal(err)
	}

	// version 2 fails validation: an enabled flag must allocate 10000 basis
	// points, but this only allocates 5000 (the variants sum to less than 100%).
	v2 := v1
	v2.Version = 2
	v2.Allocation = []Allocation{{Variation: "on", Weight: 5000}}
	if err := store.PutFlag(v2); !errors.Is(err, ErrInvalidFlag) {
		t.Fatalf("expected invalid flag error, got %v", err)
	}

	current, err := store.Flag(context.Background(), v1.Key)
	if err != nil {
		t.Fatal(err)
	}
	if current.Version != 1 {
		t.Fatalf("rejected update leaked into store: version=%d, want 1", current.Version)
	}
	if current.Allocation[0].Weight != 10000 {
		t.Fatalf("rejected update leaked into store: weight=%d, want 10000", current.Allocation[0].Weight)
	}
}

func TestPutFlagAppliesValidUpdate(t *testing.T) {
	store := NewMemoryStore()
	v1 := Flag{
		Key:        "checkout",
		Enabled:    true,
		Version:    1,
		Variations: []Variation{{Key: "on", Value: "true"}, {Key: "off", Value: "false"}},
		Allocation: []Allocation{{Variation: "on", Weight: 10000}},
	}
	if err := store.PutFlag(v1); err != nil {
		t.Fatal(err)
	}

	v2 := v1
	v2.Version = 2
	v2.Allocation = []Allocation{{Variation: "off", Weight: 10000}}
	if err := store.PutFlag(v2); err != nil {
		t.Fatal(err)
	}

	current, err := store.Flag(context.Background(), v1.Key)
	if err != nil {
		t.Fatal(err)
	}
	if current.Version != 2 {
		t.Fatalf("valid update did not advance: version=%d, want 2", current.Version)
	}
	if current.Allocation[0].Variation != "off" {
		t.Fatalf("valid update did not apply: variation=%q, want %q", current.Allocation[0].Variation, "off")
	}
}

func TestServiceRejectedPublishKeepsEffectiveVersion(t *testing.T) {
	now := time.Unix(1000, 0)
	service, err := NewService(nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	v1 := Flag{
		Key:        "checkout",
		Enabled:    true,
		Version:    1,
		Variations: []Variation{{Key: "on", Value: "true"}, {Key: "off", Value: "false"}},
		Allocation: []Allocation{{Variation: "on", Weight: 10000}},
	}
	if err := service.Import(Config{Flags: []Flag{v1}}); err != nil {
		t.Fatal(err)
	}

	// version 2 fails validation: the variants sum to only 50%, not 100%.
	v2 := v1
	v2.Version = 2
	v2.Allocation = []Allocation{{Variation: "on", Weight: 5000}}
	if err := service.Import(Config{Flags: []Flag{v2}}); !errors.Is(err, ErrInvalidFlag) {
		t.Fatalf("expected invalid flag error, got %v", err)
	}

	// "checkout"/"customer" hashes to bucket 5791. Under the rejected version 2
	// (weight 5000) that bucket falls outside the allocation and would yield
	// ErrNoVariation; the still-effective version 1 (weight 10000) allocates "on".
	decision, err := service.Evaluate(context.Background(), v1.Key, User{ID: "customer"})
	if err != nil {
		t.Fatalf("rejected update leaked into effective config: %v", err)
	}
	if decision.Reason != "allocated" || decision.Variation.Key != "on" {
		t.Fatalf("rejected update leaked into effective config: %+v", decision)
	}
}

func TestServiceSuccessfulPublishAdvancesVersion(t *testing.T) {
	now := time.Unix(1000, 0)
	service, err := NewService(nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	v1 := Flag{
		Key:        "checkout",
		Enabled:    true,
		Version:    1,
		Variations: []Variation{{Key: "on", Value: "true"}, {Key: "off", Value: "false"}},
		Allocation: []Allocation{{Variation: "on", Weight: 10000}},
	}
	if err := service.Import(Config{Flags: []Flag{v1}}); err != nil {
		t.Fatal(err)
	}

	v2 := v1
	v2.Version = 2
	v2.Allocation = []Allocation{{Variation: "off", Weight: 10000}}
	if err := service.Import(Config{Flags: []Flag{v2}}); err != nil {
		t.Fatal(err)
	}

	decision, err := service.Evaluate(context.Background(), v1.Key, User{ID: "customer"})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Reason != "allocated" || decision.Variation.Key != "off" {
		t.Fatalf("successful update did not take effect: %+v", decision)
	}
}
