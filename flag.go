package rollout

type Variation struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Allocation struct {
	Variation string `json:"variation"`
	Weight    int    `json:"weight"`
}

type Flag struct {
	Key         string       `json:"key"`
	Enabled     bool         `json:"enabled"`
	Version     int64        `json:"version"`
	Variations  []Variation  `json:"variations"`
	Allocation  []Allocation `json:"allocation"`
	SegmentKeys []string     `json:"segment_keys,omitempty"`
	Window      *Window      `json:"window,omitempty"`
}

func (f Flag) Clone() Flag {
	f.Variations = append([]Variation(nil), f.Variations...)
	f.Allocation = append([]Allocation(nil), f.Allocation...)
	f.SegmentKeys = append([]string(nil), f.SegmentKeys...)
	if f.Window != nil {
		window := *f.Window
		f.Window = &window
	}
	return f
}

func (f Flag) variation(key string) (Variation, bool) {
	for _, variation := range f.Variations {
		if variation.Key == key {
			return variation, true
		}
	}
	return Variation{}, false
}
