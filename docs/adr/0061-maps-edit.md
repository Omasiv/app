# 0061: Editing a map

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0059 (the map file), ADR 0060 (layout, discovery and the drawn graph), ADR 0055 (publish-branch commits with
  a base check). In pressroom: `core/api/maps_edit.go` (`EditMap`), `maps_edit_ops.go`.

## Context

An author draws on a map: adds nodes and edges, hides a discovered edge, labels an edge, dismisses a vanished one, renames
a node. Each change is small, and several often come together. Pressroom applies a list of ops in memory and writes the
result once, or refuses the whole list.

## Decision

1. **An edit is an ordered list of ops,** applied in memory to the map file and its layout. Nothing is written until every op
   has applied. The first op that fails refuses the whole edit as `invalid`, names the op, and writes nothing.
2. **The ops:**
   - `addNode`: a node with a key of its type. A plan node with no key gets a random `plan:` key.
   - `removeNode`: a manual node, and every manual edge that touches it. A discovered node cannot be removed; the message says
     to exclude an edge or change the scope.
   - `updateNode`: a manual node's title, note, colour or URL. Its type cannot change.
   - `addEdge`: a manual edge. Its kind is always `manual`.
   - `removeEdge`: a manual edge.
   - `excludeEdge` and `restoreEdge`: hide and show a discovered edge. A manual edge cannot be excluded.
   - `annotateEdge`: a label. A manual edge keeps it on the edge; any other edge keeps it in `annotations`, keyed by edge ID.
     Empty text removes the label.
   - `dismissEdge`: hides a vanished annotated edge for good, and drops its annotation.
   - `relinkNode`: renames a manual node to another key of the same type. Every reference moves with it: edge endpoints,
     exclusions, dismissed IDs, annotations and the saved position. A relink that would make two manual edges with the same
     endpoints, or merge two different annotations, is refused rather than merged.
3. **One commit.** The edit writes `map.yml` (through the comment-preserving patch, so comments and unknown keys survive) and
   `layout.yml` if a position moved, in one publish-branch commit, "Edit map", with the snapshot's base. An edit that changes
   nothing makes no commit.
4. **Revision check.** The caller names the revision it read. A different revision is `stale`, and nothing is written.
5. **Kinds narrowed to Omasiv's:** the edge kinds are `link`, `relation`, `tag` and `manual`; the node types are `entry`,
   `tag`, `url` and `plan`. The `note-link` kind and the `note`, `saved` and `reader` node types wait for their slices.

## Not in this slice

- **`draftPlan`.** Pressroom turns a planned node into the entry of a draft that was just made for it. That depends on the
  entry-draft flow, which is its own slice. Until then, a plan node is replaced by the author's entry by hand: remove the
  plan node and add the entry node.
- **Editing a layout without a map edit.** Saving positions and the view is the layout operation (ADR 0060), not this.
- **Index rendering.** Edits do not write `index.md`; it is rendered in the export slice.

## Consequences

- An author can shape a map: add and label edges, hide what discovery finds, dismiss what has vanished, rename nodes.
- A failed edit is safe to retry: nothing is written, and the revision is unchanged.

## Verification

- `go test ./maps -run Edit`: an added plan node gets a `plan:` key; a manual edge takes its label; a discovered edge is
  excluded and restored; a stale revision writes nothing; an invalid op after a valid one writes nothing; a discovered node
  cannot be removed, and removing a manual node drops its manual edges; a relink moves the position and the edges; a vanished
  annotated edge is shown and then dismissed; the author's comments and unknown keys survive an edit; an unsupported map is
  read-only; an edit with no ops makes no commit.
- `go test ./bridge -run MapEdit`: an edit over the JSON shapes commits; a stale revision is `stale`; an invalid op is
  `invalid`.
