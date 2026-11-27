package maps

import (
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"
)

// Discovered is the rebuilt-on-refresh layer of a mind map (discovered.yml).
// It is written whole, never patched. InputDigest identifies the inputs it was
// built from, and Truncated says the node cap cut the result short.
type Discovered struct {
	Version     int
	InputDigest string
	Nodes       []Node
	Edges       []Edge
	Truncated   bool
}

// discoveredWire is the YAML shape of discovered.yml. Keys are camelCase.
type discoveredWire struct {
	Version     int    `yaml:"version"`
	InputDigest string `yaml:"inputDigest"`
	Nodes       []Node `yaml:"nodes"`
	Edges       []Edge `yaml:"edges"`
	Truncated   bool   `yaml:"truncated"`
}

// ParseDiscovered reads a discovered.yml. The version is checked before the
// rest of the file is decoded, as ParseMap does.
func ParseDiscovered(src []byte) (Discovered, error) {
	var out Discovered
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
	var w discoveredWire
	if err := yaml.Unmarshal(src, &w); err != nil {
		return out, fmt.Errorf("%w: %v", ErrInvalidMap, err)
	}
	return Discovered{
		Version:     w.Version,
		InputDigest: w.InputDigest,
		Nodes:       w.Nodes,
		Edges:       w.Edges,
		Truncated:   w.Truncated,
	}, nil
}

// EncodeDiscovered writes a discovered.yml. Nodes are sorted by key and edges
// by ID, and no timestamp is written, so encoding the same content twice gives
// identical bytes. The input is not modified.
func EncodeDiscovered(d Discovered) ([]byte, error) {
	if d.Version != SupportedVersion {
		return nil, &UnsupportedVersionError{Version: d.Version}
	}
	buf, err := yaml.Marshal(discoveredWire{
		Version:     SupportedVersion,
		InputDigest: d.InputDigest,
		Nodes:       sortedNodes(d.Nodes),
		Edges:       sortedEdges(d.Edges),
		Truncated:   d.Truncated,
	})
	if err != nil {
		return nil, err
	}
	return buf, nil
}

// sortedNodes returns a copy of nodes ordered by key.
func sortedNodes(nodes []Node) []Node {
	out := make([]Node, len(nodes))
	copy(out, nodes)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// sortedEdges returns a copy of edges ordered by ID.
func sortedEdges(edges []Edge) []Edge {
	out := make([]Edge, len(edges))
	copy(out, edges)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out
}
