package main

import (
	"context"
	"fmt"
	"time"

	"example.com/ygw-go-06-02"
)

func main() {
	service, err := rollout.NewService(&rollout.MemoryRecorder{}, time.Now)
	if err != nil {
		panic(err)
	}
	flag := rollout.Flag{
		Key:        "new-dashboard",
		Enabled:    true,
		Version:    1,
		Variations: []rollout.Variation{{Key: "enabled", Value: "true"}},
		Allocation: []rollout.Allocation{{Variation: "enabled", Weight: 10000}},
	}
	if err := service.Import(rollout.Config{Flags: []rollout.Flag{flag}}); err != nil {
		panic(err)
	}
	decision, err := service.Evaluate(context.Background(), flag.Key, rollout.User{ID: "demo-user"})
	if err != nil {
		panic(err)
	}
	fmt.Printf("flag %s selected variation %s\n", decision.FlagKey, decision.Variation.Key)
}
