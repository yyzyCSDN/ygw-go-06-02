package rollout

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	store     *MemoryStore
	evaluator *Evaluator
}

func NewService(recorder Recorder, now func() time.Time) (*Service, error) {
	store := NewMemoryStore()
	evaluator, err := NewEvaluator(store, recorder, now)
	if err != nil {
		return nil, err
	}
	return &Service{store: store, evaluator: evaluator}, nil
}

func (s *Service) Import(config Config) error {
	for _, segment := range config.Segments {
		if err := s.store.PutSegment(segment); err != nil {
			return fmt.Errorf("publish segment %q: %w", segment.Key, err)
		}
	}
	for _, flag := range config.Flags {
		if err := s.store.PutFlag(flag); err != nil {
			return fmt.Errorf("publish flag %q: %w", flag.Key, err)
		}
	}
	return nil
}

func (s *Service) Evaluate(ctx context.Context, flagKey string, user User) (Decision, error) {
	return s.evaluator.Evaluate(ctx, flagKey, user)
}

func (s *Service) FlagKeys() []string {
	return s.store.FlagKeys()
}
