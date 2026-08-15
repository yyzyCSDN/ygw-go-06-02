package rollout

import (
	"fmt"
	"strings"
)

func ValidateFlag(flag Flag) error {
	if strings.TrimSpace(flag.Key) == "" || flag.Version < 1 {
		return ErrInvalidFlag
	}
	variations := make(map[string]struct{}, len(flag.Variations))
	for _, variation := range flag.Variations {
		if strings.TrimSpace(variation.Key) == "" {
			return fmt.Errorf("%w: empty variation key", ErrInvalidFlag)
		}
		if _, exists := variations[variation.Key]; exists {
			return fmt.Errorf("%w: duplicate variation %q", ErrInvalidFlag, variation.Key)
		}
		variations[variation.Key] = struct{}{}
	}
	weight := 0
	for _, allocation := range flag.Allocation {
		if _, exists := variations[allocation.Variation]; !exists || allocation.Weight < 0 {
			return fmt.Errorf("%w: invalid allocation for %q", ErrInvalidFlag, allocation.Variation)
		}
		weight += allocation.Weight
	}
	if flag.Enabled && (len(flag.Variations) == 0 || weight != 10000) {
		return fmt.Errorf("%w: enabled flag must allocate 10000 basis points", ErrInvalidFlag)
	}
	if flag.Window != nil && !flag.Window.Valid() {
		return fmt.Errorf("%w: invalid activation window", ErrInvalidFlag)
	}
	return nil
}

func ValidateSegment(segment Segment) error {
	if strings.TrimSpace(segment.Key) == "" || len(segment.Conditions) == 0 {
		return ErrInvalidSegment
	}
	for _, condition := range segment.Conditions {
		if strings.TrimSpace(condition.Attribute) == "" || len(condition.Values) == 0 {
			return ErrInvalidSegment
		}
		switch condition.Operator {
		case OperatorEquals, OperatorOneOf, OperatorPrefix:
		default:
			return ErrInvalidSegment
		}
	}
	return nil
}
