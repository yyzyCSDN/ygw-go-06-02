package rollout

import "time"

type Window struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

func (w Window) Valid() bool {
	return !w.StartsAt.IsZero() && !w.EndsAt.IsZero() && w.EndsAt.After(w.StartsAt)
}

func (w Window) ActiveAt(now time.Time) bool {
	return !now.Before(w.StartsAt) && now.Before(w.EndsAt)
}
