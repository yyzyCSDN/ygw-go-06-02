package rollout

func Allocate(flag Flag, bucket int) (Variation, error) {
	if bucket < 0 || bucket >= 10000 {
		return Variation{}, ErrNoVariation
	}
	upper := 0
	for _, allocation := range flag.Allocation {
		upper += allocation.Weight
		if bucket < upper {
			if variation, ok := flag.variation(allocation.Variation); ok {
				return variation, nil
			}
			return Variation{}, ErrNoVariation
		}
	}
	return Variation{}, ErrNoVariation
}
