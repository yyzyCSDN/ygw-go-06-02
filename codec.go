package rollout

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type Config struct {
	Flags    []Flag    `json:"flags"`
	Segments []Segment `json:"segments"`
}

func DecodeConfig(data []byte) (Config, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("decode rollout config: %w", err)
	}
	for _, segment := range config.Segments {
		if err := ValidateSegment(segment); err != nil {
			return Config{}, fmt.Errorf("segment %q: %w", segment.Key, err)
		}
	}
	for _, flag := range config.Flags {
		if err := ValidateFlag(flag); err != nil {
			return Config{}, fmt.Errorf("flag %q: %w", flag.Key, err)
		}
	}
	return config, nil
}

func EncodeConfig(config Config) ([]byte, error) {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode rollout config: %w", err)
	}
	return data, nil
}
