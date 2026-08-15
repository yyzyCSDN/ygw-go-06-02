package rollout

import (
	"context"
	"sort"
	"sync"
)

type Store interface {
	Flag(context.Context, string) (Flag, error)
	Segment(context.Context, string) (Segment, error)
}

type MemoryStore struct {
	mu       sync.RWMutex
	flags    map[string]Flag
	segments map[string]Segment
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{flags: make(map[string]Flag), segments: make(map[string]Segment)}
}

func (s *MemoryStore) PutFlag(flag Flag) error {
	if err := ValidateFlag(flag); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, exists := s.flags[flag.Key]; exists && flag.Version <= current.Version {
		return ErrVersionNotAdvanced
	}
	s.flags[flag.Key] = flag.Clone()
	return nil
}

func (s *MemoryStore) PutSegment(segment Segment) error {
	if err := ValidateSegment(segment); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.segments[segment.Key] = segment.Clone()
	return nil
}

func (s *MemoryStore) Flag(ctx context.Context, key string) (Flag, error) {
	if err := ctx.Err(); err != nil {
		return Flag{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	flag, exists := s.flags[key]
	if !exists {
		return Flag{}, ErrFlagNotFound
	}
	return flag.Clone(), nil
}

func (s *MemoryStore) Segment(ctx context.Context, key string) (Segment, error) {
	if err := ctx.Err(); err != nil {
		return Segment{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	segment, exists := s.segments[key]
	if !exists {
		return Segment{}, ErrSegmentNotFound
	}
	return segment.Clone(), nil
}

func (s *MemoryStore) FlagKeys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := make([]string, 0, len(s.flags))
	for key := range s.flags {
		if _, err := s.Flag(context.Background(), key); err == nil {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}
