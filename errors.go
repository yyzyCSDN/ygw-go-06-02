package rollout

import "errors"

var (
	ErrFlagNotFound       = errors.New("feature flag not found")
	ErrSegmentNotFound    = errors.New("audience segment not found")
	ErrInvalidFlag        = errors.New("invalid feature flag")
	ErrInvalidSegment     = errors.New("invalid audience segment")
	ErrNoVariation        = errors.New("no variation allocated")
	ErrVersionNotAdvanced = errors.New("feature flag version did not advance")
)
