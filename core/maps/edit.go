package maps

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// Op is one author edit to a map (ADR 0061). Name says which change; each op reads only the fields it needs: Node for
// addNode and updateNode, Edge for the edge ops, Key for removeNode and updateNode, Key and NewKey for relinkNode and draftPlan,
// and Text for annotateEdge and draftPlan. Place is where addNode and placeNode put the node (ADR 0145).
//
// Names: addNode, removeNode, updateNode, addEdge, removeEdge, excludeEdge, restoreEdge, annotateEdge, dismissEdge,
// relinkNode, draftPlan, placeNode.
type Op struct {
	Name   string
	Node   *Node
	Edge   *Edge
	Key    string
	NewKey string
	Text   string
	Place  *Position
}

// mapEdit is the author layer of one map, and its layout, as ops change them in memory. Nothing is written until every op
// has applied.
type mapEdit struct {
	m MapFile
	l Layout
}

// invalidOp describes an op that cannot apply. It wraps ErrInvalid.
func invalidOp(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

// knownEdgeKind reports whether k is an edge kind a map can name. Kinds this build does not create are still named: an
// edge of one can be excluded, labelled or dismissed.
func knownEdgeKind(k EdgeKind) bool {
	switch k {
	case KindLink, KindNoteLink, KindRelation, KindTag, KindManual:
		return true
	}
	return false
}

// creatableNodeType reports whether an author may add a node of type t. Reader items cannot be added yet (ADR 0141).
func creatableNodeType(t NodeType) bool {
	switch t {
	case Note, Saved, Entry, Tag, URL, Plan:
		return true
	}
	return false
}

// checkEdge requires an edge whose endpoints have known key types and whose kind is one a map can name.
func checkEdge(e *Edge) error {
	if e == nil {
		return invalidOp("this op needs an edge")
	}
	if _, ok := TypeOf(e.From); !ok {
		return invalidOp("edge endpoint %q has no known node type", e.From)
	}
	if _, ok := TypeOf(e.To); !ok {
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
		return "", fmt.Errorf("maps: plan key: %w", err)
	}
	return PlanKey(hex.EncodeToString(b[:])), nil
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

// placeNode saves where the node with key is drawn.
func (st *mapEdit) placeNode(key string, at *Position) error {
	if _, ok := TypeOf(key); !ok {
		return invalidOp("key %q has no known node type", key)
	}
	if at == nil {
		return invalidOp("placeNode needs a place")
	}
	if err := finite(CanvasLayout{Positions: map[string]Position{key: *at}}); err != nil {
		return err
	}
	st.l.Version = SupportedVersion
	st.l.Positions[key] = *at
	return nil
}

// addNode adds a manual node. A planned node without a key gets a new one, and a web address gets the key that discovery
// would give it.
func (st *mapEdit) addNode(in *Node, at *Position) error {
	if in == nil {
		return invalidOp("addNode needs a node")
	}
	n := *in
	if n.Key == "" {
		switch {
		case n.Type == Plan:
			key, err := newPlanKey()
			if err != nil {
				return err
			}
			n.Key = key
		case n.Type == URL && strings.TrimSpace(n.URL) != "":
			n.Key = URLKey(n.URL)
		default:
			return invalidOp("a %s node needs a key", n.Type)
		}
	}
	typ, ok := TypeOf(n.Key)
	if !ok {
		return invalidOp("node key %q has no known type", n.Key)
	}
	if !creatableNodeType(typ) {
		return invalidOp("a %s node cannot be added by hand", typ)
	}
	if typ != n.Type {
		return invalidOp("node key %q is a %s key, not a %s", n.Key, typ, n.Type)
	}
	if st.manualNodeIndex(n.Key) >= 0 {
		return invalidOp("node %q is already on the map", n.Key)
	}
	if len(st.m.Nodes) >= MaxNodes {
		return invalidOp("a map may hold at most %d manual nodes", MaxNodes)
	}
	st.m.Nodes = append(st.m.Nodes, n)
	if at != nil {
		return st.placeNode(n.Key, at)
	}
	return nil
}

func (st *mapEdit) updateNode(in *Node, key string) error {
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
		return invalidOp("node %q cannot change type from %s to %s", target, st.m.Nodes[i].Type, n.Type)
	}
	st.m.Nodes[i] = n
	return nil
}

// removeNode drops a manual node and every manual edge that touches it. A node discovery found is not a manual node, so it
// cannot be removed here.
func (st *mapEdit) removeNode(key string) error {
	i := st.manualNodeIndex(key)
	if i < 0 {
		return invalidOp("%q is not a manual node on this map; to hide a discovered node, exclude one of its edges or edit the map's scope", key)
	}
	st.m.Nodes = append(st.m.Nodes[:i], st.m.Nodes[i+1:]...)
	kept := st.m.Edges[:0]
	for _, e := range st.m.Edges {
		if e.From != key && e.To != key {
			kept = append(kept, e)
		}
	}
	st.m.Edges = kept
	if typ, _ := TypeOf(key); typ == Plan {
		// Nothing else can bring a planned node back, so its place goes too.
		delete(st.l.Positions, key)
	}
	return nil
}

func (st *mapEdit) addEdge(in *Edge) error {
	if in == nil {
		return invalidOp("addEdge needs an edge")
	}
	if _, ok := TypeOf(in.From); !ok {
		return invalidOp("edge endpoint %q has no known node type", in.From)
	}
	if _, ok := TypeOf(in.To); !ok {
		return invalidOp("edge endpoint %q has no known node type", in.To)
	}
	e := *in
	e.Kind = KindManual
	if st.manualEdgeIndex(e.From, e.To) >= 0 {
		return invalidOp("edge %s -> %s is already on the map", e.From, e.To)
	}
	st.m.Edges = append(st.m.Edges, e)
	return nil
}

func (st *mapEdit) removeEdge(in *Edge) error {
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

// discoveredEdge checks an edge op that targets a discovered edge: a valid edge whose kind is not manual.
func discoveredEdge(in *Edge) error {
	if err := checkEdge(in); err != nil {
		return err
	}
	if in.Kind == KindManual {
		return invalidOp("edge %s -> %s is a manual edge; this op needs a discovered edge", in.From, in.To)
	}
	return nil
}

func (st *mapEdit) excludeEdge(in *Edge) error {
	if err := discoveredEdge(in); err != nil {
		return err
	}
	st.m.Exclusions = addSorted(st.m.Exclusions, in.ID())
	return nil
}

func (st *mapEdit) restoreEdge(in *Edge) error {
	if err := discoveredEdge(in); err != nil {
		return err
	}
	st.m.Exclusions = removeString(st.m.Exclusions, in.ID())
	return nil
}

// annotateEdge sets the label of an edge. A manual edge keeps its label on the edge itself; any other edge keeps it in
// Annotations, keyed by edge ID. Empty text removes the label.
func (st *mapEdit) annotateEdge(in *Edge, text string) error {
	if err := checkEdge(in); err != nil {
		return err
	}
	if in.Kind == KindManual {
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
func (st *mapEdit) dismissEdge(in *Edge) error {
	if err := checkEdge(in); err != nil {
		return err
	}
	st.m.Dismissed = addSorted(st.m.Dismissed, in.ID())
	delete(st.m.Annotations, in.ID())
	return nil
}

// relinkNode renames a manual node from key to newKey of the same type. Every reference to the old key moves too: manual
// edge endpoints, exclusions, dismissed IDs, annotations and the saved canvas position.
func (st *mapEdit) relinkNode(key, newKey string) error {
	if key == "" || newKey == "" {
		return invalidOp("relinkNode needs a key and a newKey")
	}
	oldType, ok := TypeOf(key)
	if !ok {
		return invalidOp("key %q has no known node type", key)
	}
	newType, ok := TypeOf(newKey)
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

// draftPlan turns a planned node into the entry that was just made from it. The node keeps its note, edges, annotations and
// place; title, when set, becomes its title.
func (st *mapEdit) draftPlan(key, newKey, title string) error {
	if typ, ok := TypeOf(key); !ok || typ != Plan {
		return invalidOp("draftPlan needs a planned node, got %q", key)
	}
	if typ, ok := TypeOf(newKey); !ok || typ != Entry {
		return invalidOp("draftPlan needs an entry to turn it into, got %q", newKey)
	}
	if err := st.rekeyNode(key, newKey); err != nil {
		return err
	}
	i := st.manualNodeIndex(newKey)
	st.m.Nodes[i].Type = Entry
	if title != "" {
		st.m.Nodes[i].Title = title
	}
	return nil
}

// rekeyNode moves manual node key to newKey and every reference to it. The callers have checked the keys; this checks only
// what the move itself needs.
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

// checkManualEdgesUnique requires no two manual edges share endpoints. A relink that would create one is invalid rather
// than silently merged.
func checkManualEdgesUnique(edges []Edge) error {
	seen := make(map[string]bool, len(edges))
	for _, e := range edges {
		id := Edge{From: e.From, To: e.To, Kind: KindManual}.ID()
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
	return Edge{From: from, To: to, Kind: EdgeKind(kind)}.ID()
}

// rekeyIDs rewrites every edge ID in ids, keeping the list sorted and free of duplicates.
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
func (st *mapEdit) apply(op Op) error {
	switch op.Name {
	case "addNode":
		return st.addNode(op.Node, op.Place)
	case "placeNode":
		return st.placeNode(op.Key, op.Place)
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
	return invalidOp("unknown op %q", op.Name)
}

// Edit applies ops in order to map id and commits the result in one commit, "Edit map". expectedRevision
// must match the map as it is now, or the edit is ErrStale. An invalid op aborts the whole edit with ErrInvalid and writes
// nothing. An edit that changes nothing makes no commit.
func Edit(ctx context.Context, s Store, id, expectedRevision string, ops []Op, now time.Time) (View, error) {
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	f, err := readMapFiles(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	if p.revision != expectedRevision {
		return View{}, ErrStale
	}
	in, err := s.Library(ctx)
	if err != nil {
		return View{}, err
	}
	st := mapEdit{m: p.m, l: p.l}
	st.m.Nodes = append([]Node(nil), p.m.Nodes...)
	st.m.Edges = append([]Edge(nil), p.m.Edges...)
	st.m.Exclusions = append([]string(nil), p.m.Exclusions...)
	st.m.Dismissed = append([]string(nil), p.m.Dismissed...)
	st.m.Annotations = make(map[string]string, len(p.m.Annotations))
	for k, v := range p.m.Annotations {
		st.m.Annotations[k] = v
	}
	st.l.Positions = make(map[string]Position, len(p.l.Positions))
	for k, v := range p.l.Positions {
		st.l.Positions[k] = v
	}
	for i, op := range ops {
		if err := st.apply(op); err != nil {
			return View{}, fmt.Errorf("op %d (%s): %w", i, op.Name, err)
		}
	}
	mapYML, err := PatchMap(f.mapYML, MapEdit{
		Nodes:       &st.m.Nodes,
		Edges:       &st.m.Edges,
		Exclusions:  &st.m.Exclusions,
		Dismissed:   &st.m.Dismissed,
		Annotations: &st.m.Annotations,
	}, now)
	if err != nil {
		return View{}, err
	}
	var changes []repo.Change
	next := f
	if !bytes.Equal(mapYML, f.mapYML) {
		changes = append(changes, repo.Change{Path: path.Join(dir, "map.yml"), Content: mapYML})
		next.mapYML = mapYML
	}
	if !reflect.DeepEqual(st.l, p.l) {
		layoutYML, err := EncodeLayout(st.l)
		if err != nil {
			return View{}, err
		}
		changes = append(changes, repo.Change{Path: path.Join(dir, "layout.yml"), Content: layoutYML})
		next.layoutYML = layoutYML
	}
	if len(changes) > 0 {
		if err := s.Commit(changes, "Edit map"); err != nil {
			return View{}, err
		}
	}
	return viewOfFiles(id, next, in)
}
