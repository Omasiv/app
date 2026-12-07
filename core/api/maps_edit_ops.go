package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/omasiv/app/core/maps"
)

// mapEdit is the author layer of one map, and its layout, as ops change them in
// memory. Nothing is written until every op has applied.
type mapEdit struct {
	m maps.MapFile
	l maps.Layout
}

// invalidOp describes an op that cannot apply. It wraps ErrMapInvalid.
func invalidOp(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrMapInvalid}, args...)...)
}

// knownEdgeKind reports whether k is an edge kind a map can name.
func knownEdgeKind(k maps.EdgeKind) bool {
	switch k {
	case maps.KindLink, maps.KindNoteLink, maps.KindRelation, maps.KindTag, maps.KindManual:
		return true
	}
	return false
}

// checkEdge requires an edge whose endpoints have known key types and whose
// kind is one a map can name.
func checkEdge(e *maps.Edge) error {
	if e == nil {
		return invalidOp("this op needs an edge")
	}
	if _, ok := maps.TypeOf(e.From); !ok {
		return invalidOp("edge endpoint %q has no known node type", e.From)
	}
	if _, ok := maps.TypeOf(e.To); !ok {
		return invalidOp("edge endpoint %q has no known node type", e.To)
	}
	if !knownEdgeKind(e.Kind) {
		return invalidOp("edge kind %q is unknown", e.Kind)
	}
	return nil
}

// newPlanKey returns a fresh key for a planned node.
func newPlanKey() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("api: plan key: %w", err)
	}
	return maps.PlanKey(hex.EncodeToString(b[:])), nil
}

// manualNodeIndex returns the index of the manual node with key, or -1.
func (st *mapEdit) manualNodeIndex(key string) int {
	for i, n := range st.m.Nodes {
		if n.Key == key {
			return i
		}
	}
	return -1
}

// manualEdgeIndex returns the index of the manual edge from→to, or -1.
func (st *mapEdit) manualEdgeIndex(from, to string) int {
	for i, e := range st.m.Edges {
		if e.From == from && e.To == to {
			return i
		}
	}
	return -1
}

func (st *mapEdit) addNode(in *maps.Node) error {
	if in == nil {
		return invalidOp("addNode needs a node")
	}
	n := *in
	if n.Key == "" {
		if n.Type != maps.Plan {
			return invalidOp("a %s node needs a key", n.Type)
		}
		key, err := newPlanKey()
		if err != nil {
			return err
		}
		n.Key = key
	}
	typ, ok := maps.TypeOf(n.Key)
	if !ok {
		return invalidOp("node key %q has no known type", n.Key)
	}
	if typ != n.Type {
		return invalidOp("node key %q is a %s key, not a %s", n.Key, typ, n.Type)
	}
	if st.manualNodeIndex(n.Key) >= 0 {
		return invalidOp("node %q is already on the map", n.Key)
	}
	if len(st.m.Nodes) >= maps.MaxNodes {
		return invalidOp("a map may hold at most %d manual nodes", maps.MaxNodes)
	}
	st.m.Nodes = append(st.m.Nodes, n)
	return nil
}

func (st *mapEdit) updateNode(in *maps.Node, key string) error {
	if in == nil {
		return invalidOp("updateNode needs a node")
	}
	if key != "" && in.Key != "" && key != in.Key {
		return invalidOp("updateNode key %q does not match node key %q", key, in.Key)
	}
	target := key
	if target == "" {
		target = in.Key
	}
	i := st.manualNodeIndex(target)
	if i < 0 {
		return invalidOp("node %q is not a manual node on this map", target)
	}
	n := *in
	n.Key = target
	if n.Type != st.m.Nodes[i].Type {
		return invalidOp(
			"node %q cannot change type from %s to %s",
			target,
			st.m.Nodes[i].Type,
			n.Type,
		)
	}
	st.m.Nodes[i] = n
	return nil
}

// removeNode drops a manual node and every manual edge that touches it. A node
// the scope discovered is not a manual node, so it cannot be removed here.
func (st *mapEdit) removeNode(key string) error {
	i := st.manualNodeIndex(key)
	if i < 0 {
		return invalidOp(
			"%q is not a manual node on this map; to hide a discovered node, exclude one of its edges or edit the map's scope",
			key,
		)
	}
	st.m.Nodes = append(st.m.Nodes[:i], st.m.Nodes[i+1:]...)
	kept := st.m.Edges[:0]
	for _, e := range st.m.Edges {
		if e.From != key && e.To != key {
			kept = append(kept, e)
		}
	}
	st.m.Edges = kept
	return nil
}

func (st *mapEdit) addEdge(in *maps.Edge) error {
	if in == nil {
		return invalidOp("addEdge needs an edge")
	}
	if _, ok := maps.TypeOf(in.From); !ok {
		return invalidOp("edge endpoint %q has no known node type", in.From)
	}
	if _, ok := maps.TypeOf(in.To); !ok {
		return invalidOp("edge endpoint %q has no known node type", in.To)
	}
	e := *in
	e.Kind = maps.KindManual
	if st.manualEdgeIndex(e.From, e.To) >= 0 {
		return invalidOp("edge %s -> %s is already on the map", e.From, e.To)
	}
	st.m.Edges = append(st.m.Edges, e)
	return nil
}

func (st *mapEdit) removeEdge(in *maps.Edge) error {
	if in == nil {
		return invalidOp("removeEdge needs an edge")
	}
	i := st.manualEdgeIndex(in.From, in.To)
	if i < 0 {
		return invalidOp("no manual edge %s -> %s to remove", in.From, in.To)
	}
	st.m.Edges = append(st.m.Edges[:i], st.m.Edges[i+1:]...)
	return nil
}

// discoveredEdge checks an edge op that targets a discovered edge: a valid edge
// whose kind is not manual.
func discoveredEdge(in *maps.Edge) error {
	if err := checkEdge(in); err != nil {
		return err
	}
	if in.Kind == maps.KindManual {
		return invalidOp(
			"edge %s -> %s is a manual edge; this op needs a discovered edge",
			in.From,
			in.To,
		)
	}
	return nil
}

func (st *mapEdit) excludeEdge(in *maps.Edge) error {
	if err := discoveredEdge(in); err != nil {
		return err
	}
	st.m.Exclusions = addSorted(st.m.Exclusions, in.ID())
	return nil
}

func (st *mapEdit) restoreEdge(in *maps.Edge) error {
	if err := discoveredEdge(in); err != nil {
		return err
	}
	st.m.Exclusions = removeString(st.m.Exclusions, in.ID())
	return nil
}

// annotateEdge sets the label of an edge. A manual edge keeps its label on the
// edge itself; any other edge keeps it in Annotations, keyed by edge ID. Empty
// text removes the label.
func (st *mapEdit) annotateEdge(in *maps.Edge, text string) error {
	if err := checkEdge(in); err != nil {
		return err
	}
	if in.Kind == maps.KindManual {
		i := st.manualEdgeIndex(in.From, in.To)
		if i < 0 {
			return invalidOp("no manual edge %s -> %s to annotate", in.From, in.To)
		}
		st.m.Edges[i].Label = text
		return nil
	}
	id := in.ID()
	if text == "" {
		delete(st.m.Annotations, id)
		return nil
	}
	st.m.Annotations[id] = text
	return nil
}

// dismissEdge hides a vanished annotated edge for good and drops its annotation.
func (st *mapEdit) dismissEdge(in *maps.Edge) error {
	if err := checkEdge(in); err != nil {
		return err
	}
	st.m.Dismissed = addSorted(st.m.Dismissed, in.ID())
	delete(st.m.Annotations, in.ID())
	return nil
}

// relinkNode renames a manual node from key to newKey of the same type. Every
// reference to the old key moves too: manual edge endpoints, exclusions,
// dismissed IDs, annotations and the saved canvas position.
func (st *mapEdit) relinkNode(key, newKey string) error {
	if key == "" || newKey == "" {
		return invalidOp("relinkNode needs a key and a newKey")
	}
	oldType, ok := maps.TypeOf(key)
	if !ok {
		return invalidOp("key %q has no known node type", key)
	}
	newType, ok := maps.TypeOf(newKey)
	if !ok {
		return invalidOp("newKey %q has no known node type", newKey)
	}
	if oldType != newType {
		return invalidOp("relink cannot change type from %s to %s", oldType, newType)
	}
	if key == newKey {
		return invalidOp("relink needs two different keys")
	}
	return st.rekeyNode(key, newKey)
}

// draftPlan turns a Planned node into the entry node of a draft that was just
// made for it. The node keeps its edges, annotations and position; text, when
// set, becomes its title.
func (st *mapEdit) draftPlan(key, newKey, title string) error {
	if typ, ok := maps.TypeOf(key); !ok || typ != maps.Plan {
		return invalidOp("draftPlan needs a planned node key, got %q", key)
	}
	if typ, ok := maps.TypeOf(newKey); !ok || typ != maps.Entry {
		return invalidOp("draftPlan needs an entry key, got %q", newKey)
	}
	if err := st.rekeyNode(key, newKey); err != nil {
		return err
	}
	i := st.manualNodeIndex(newKey)
	st.m.Nodes[i].Type = maps.Entry
	if title != "" {
		st.m.Nodes[i].Title = title
	}
	return nil
}

// rekeyNode moves manual node key to newKey and every reference to it. The
// callers have checked the keys; this checks only what the move itself needs.
func (st *mapEdit) rekeyNode(key, newKey string) error {
	i := st.manualNodeIndex(key)
	if i < 0 {
		return invalidOp("node %q is not a manual node on this map", key)
	}
	if st.manualNodeIndex(newKey) >= 0 {
		return invalidOp("node %q is already on the map", newKey)
	}
	st.m.Nodes[i].Key = newKey

	for j, e := range st.m.Edges {
		if e.From == key {
			e.From = newKey
		}
		if e.To == key {
			e.To = newKey
		}
		st.m.Edges[j] = e
	}
	if err := checkManualEdgesUnique(st.m.Edges); err != nil {
		return err
	}

	st.m.Exclusions = rekeyIDs(st.m.Exclusions, key, newKey)
	st.m.Dismissed = rekeyIDs(st.m.Dismissed, key, newKey)

	annotations := make(map[string]string, len(st.m.Annotations))
	for id, text := range st.m.Annotations {
		nid := rekeyEdgeID(id, key, newKey)
		if prev, dup := annotations[nid]; dup && prev != text {
			return invalidOp("relink would merge two different annotations onto %s", nid)
		}
		annotations[nid] = text
	}
	st.m.Annotations = annotations

	if p, ok := st.l.Positions[key]; ok {
		st.l.Positions[newKey] = p
		delete(st.l.Positions, key)
	}
	return nil
}

// checkManualEdgesUnique requires no two manual edges share endpoints. A relink
// that would create one is invalid rather than silently merged.
func checkManualEdgesUnique(edges []maps.Edge) error {
	seen := make(map[string]bool, len(edges))
	for _, e := range edges {
		id := maps.Edge{From: e.From, To: e.To, Kind: maps.KindManual}.ID()
		if seen[id] {
			return invalidOp("relink would duplicate the manual edge %s -> %s", e.From, e.To)
		}
		seen[id] = true
	}
	return nil
}

// rekeyEdgeID returns the edge ID id with endpoint oldKey replaced by newKey.
func rekeyEdgeID(id, oldKey, newKey string) string {
	cut := strings.LastIndex(id, "|")
	if cut < 0 {
		return id
	}
	kind, rest := id[cut+1:], id[:cut]
	sep := strings.Index(rest, "|")
	if sep < 0 {
		return id
	}
	from, to := rest[:sep], rest[sep+1:]
	if from == oldKey {
		from = newKey
	}
	if to == oldKey {
		to = newKey
	}
	return maps.Edge{From: from, To: to, Kind: maps.EdgeKind(kind)}.ID()
}

// rekeyIDs rewrites every edge ID in ids, keeping the list sorted and free of
// duplicates.
func rekeyIDs(ids []string, oldKey, newKey string) []string {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[rekeyEdgeID(id, oldKey, newKey)] = true
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// addSorted adds id to a sorted list, once.
func addSorted(list []string, id string) []string {
	for _, v := range list {
		if v == id {
			return list
		}
	}
	out := append(append([]string(nil), list...), id)
	sort.Strings(out)
	return out
}

// removeString removes id from list.
func removeString(list []string, id string) []string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		if v != id {
			out = append(out, v)
		}
	}
	return out
}

// apply runs one op against the in-memory map.
func (st *mapEdit) apply(op MapOp) error {
	switch op.Op {
	case "addNode":
		return st.addNode(op.Node)
	case "removeNode":
		return st.removeNode(op.Key)
	case "updateNode":
		return st.updateNode(op.Node, op.Key)
	case "addEdge":
		return st.addEdge(op.Edge)
	case "removeEdge":
		return st.removeEdge(op.Edge)
	case "excludeEdge":
		return st.excludeEdge(op.Edge)
	case "restoreEdge":
		return st.restoreEdge(op.Edge)
	case "annotateEdge":
		return st.annotateEdge(op.Edge, op.Text)
	case "dismissEdge":
		return st.dismissEdge(op.Edge)
	case "relinkNode":
		return st.relinkNode(op.Key, op.NewKey)
	case "draftPlan":
		return st.draftPlan(op.Key, op.NewKey, op.Text)
	}
	return invalidOp("unknown op %q", op.Op)
}

// finite reports whether every number in the layout is a real number.
func finite(l maps.Layout) error {
	check := func(v float64, what string) error {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return invalidOp("%s must be a finite number", what)
		}
		return nil
	}
	for key, p := range l.Positions {
		if err := check(p.X, "position x of "+key); err != nil {
			return err
		}
		if err := check(p.Y, "position y of "+key); err != nil {
			return err
		}
	}
	for what, v := range map[string]float64{"view x": l.View.X, "view y": l.View.Y, "view zoom": l.View.Zoom} {
		if err := check(v, what); err != nil {
			return err
		}
	}
	return nil
}
