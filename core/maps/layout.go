package maps

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// View is the saved pan and zoom of a map canvas.
type View struct {
	X    float64 `json:"x"    yaml:"x"`
	Y    float64 `json:"y"    yaml:"y"`
	Zoom float64 `json:"zoom" yaml:"zoom"`
}

// Layout is the per-device canvas state of a mind map (layout.yml): where each
// node sits and where the view is. Positions are keyed by node key.
type Layout struct {
	Version   int                 `json:"version"   yaml:"version"`
	Positions map[string]Position `json:"positions" yaml:"positions"`
	View      View                `json:"view"      yaml:"view"`
}

// layoutWire is the YAML shape of layout.yml. Keys are camelCase.
type layoutWire struct {
	Version   int                 `yaml:"version"`
	Positions map[string]Position `yaml:"positions"`
	View      View                `yaml:"view"`
}

// ParseLayout reads a layout.yml. Nil or empty input is an empty layout at the
// supported version, not an error.
func ParseLayout(src []byte) (Layout, error) {
	var out Layout
	if len(src) == 0 {
		return Layout{Version: SupportedVersion, Positions: map[string]Position{}}, nil
	}
	if len(src) > maxFileBytes {
		return out, fmt.Errorf("%w: file is larger than %d bytes", ErrInvalidMap, maxFileBytes)
	}
	var head struct {
		Version *int `yaml:"version"`
	}
	if err := yaml.Unmarshal(src, &head); err != nil {
		return out, fmt.Errorf("%w: %v", ErrInvalidMap, err)
	}
	if head.Version == nil {
		return out, fmt.Errorf("%w: missing version", ErrInvalidMap)
	}
	if *head.Version != SupportedVersion {
		return out, &UnsupportedVersionError{Version: *head.Version}
	}
	var w layoutWire
	if err := yaml.Unmarshal(src, &w); err != nil {
		return out, fmt.Errorf("%w: %v", ErrInvalidMap, err)
	}
	if w.Positions == nil {
		w.Positions = map[string]Position{}
	}
	return Layout{
		Version:   w.Version,
		Positions: w.Positions,
		View:      w.View,
	}, nil
}

// EncodeLayout writes a layout.yml. yaml sorts the position keys, so encoding
// the same layout twice gives identical bytes.
func EncodeLayout(l Layout) ([]byte, error) {
	if l.Version != SupportedVersion {
		return nil, &UnsupportedVersionError{Version: l.Version}
	}
	positions := l.Positions
	if positions == nil {
		positions = map[string]Position{}
	}
	buf, err := yaml.Marshal(layoutWire{
		Version:   SupportedVersion,
		Positions: positions,
		View:      l.View,
	})
	if err != nil {
		return nil, err
	}
	return buf, nil
}
