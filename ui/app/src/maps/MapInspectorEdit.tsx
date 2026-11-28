import { Button, Divider, RowButton, TextArea, TextField } from "@pressroom/components";
import { KindGlyph } from "./KindGlyph";
import { nodeLabel } from "./nodeLabel";
import type { MapEdge, MapGraphEdge, MapGraphNode, MapOp } from "@pressroom/bridge";
import { useState } from "react";
import { edgeId } from "./MapCanvas";
import { toEdge, validColour } from "./mapOps";
import { MAP_WORDS as W } from "./words";

/** What the inspector can change, and the flows it starts. */
export interface InspectorEdits {
  busy: boolean;
  /** Resolves "" when the change was made, else why it was not. */
  apply(ops: MapOp[]): Promise<string>;
  /** The node a connection starts from, while the author picks the other end. */
  connecting: MapGraphNode | null;
  connectLabel: string;
  onConnectLabel(label: string): void;
  onStartConnect(node: MapGraphNode): void;
  onCancelConnect(): void;
  /** The nodes a connection can end at. */
  targets: MapGraphNode[];
  /** Ends the connection being drawn at this node. */
  onConnectTo(key: string): void;
  onRelink(node: MapGraphNode): void;
  /** Clears the selection, after the selected thing has been removed. */
  onDeselect(): void;
}

/** The picking of a connection's other end: its label, and how to stop. */
export function ConnectPanel({ from, edits }: { from: MapGraphNode; edits: InspectorEdits }) {
  const [query, setQuery] = useState("");
  const q = query.trim().toLowerCase();
  const matches = edits.targets
    .filter((n) => n.key !== from.key && (q === "" || nodeLabel(n).toLowerCase().includes(q)))
    .sort((a, b) => nodeLabel(a).localeCompare(nodeLabel(b)) || (a.key < b.key ? -1 : 1));
  return (
    <div className="pr-map-detail">
      <h3 className="pr-map-detail-title">{W.connectingFrom(nodeLabel(from))}</h3>
      <p className="pr-map-help">{W.connectHelp}</p>
      <TextField
        label={W.connectLabelField}
        value={edits.connectLabel}
        onChange={edits.onConnectLabel}
      />
      <TextField
        label={W.pickTargetField}
        help={W.pickTargetHelp}
        value={query}
        onChange={setQuery}
        input={{
          onKeyDown: (e) => {
            if (e.key === "Enter" && matches[0] && !edits.busy) {
              e.preventDefault();
              edits.onConnectTo(matches[0].key);
            }
          },
        }}
      />
      <ul className="pr-map-kind-rows pr-map-targets" aria-label={W.pickTargetField}>
        {matches.length === 0 && <li className="pr-map-help">{W.pickTargetNone}</li>}
        {matches.slice(0, 50).map((n) => (
          <li key={n.key}>
            <RowButton
              disabled={edits.busy}
              onPress={() => edits.onConnectTo(n.key)}
              aria-label={W.connectTo(nodeLabel(n))}
            >
              <span className="pr-map-kind-row">
                <KindGlyph type={n.type} missing={n.missing} />
                <span className="pr-map-kind-name">{nodeLabel(n)}</span>
              </span>
            </RowButton>
          </li>
        ))}
      </ul>
      <Button size="small" onPress={edits.onCancelConnect}>
        {W.cancelConnect}
      </Button>
    </div>
  );
}

/** Edits to a selected node: its fields when the author made it, and the flows that apply. */
export function NodeEdit({
  node,
  editing,
  edits,
}: {
  node: MapGraphNode;
  /** The edit form is open (the Edit button). */
  editing: boolean;
  edits: InspectorEdits;
}) {
  return (
    <div className="pr-map-edit">
      {node.manual && editing && <NodeForm key={node.key} node={node} edits={edits} />}
      {node.manual && node.missing && node.type === "entry" && (
        <Button size="small" disabled={edits.busy} onPress={() => edits.onRelink(node)}>
          {W.relinkButton}
        </Button>
      )}
    </div>
  );
}

function NodeForm({ node, edits }: { node: MapGraphNode; edits: InspectorEdits }) {
  const [title, setTitle] = useState(node.title);
  const [note, setNote] = useState(node.note);
  const [color, setColor] = useState(node.color);
  const colourOk = validColour(color.trim());
  const canSave = colourOk && title.trim() !== "" && !edits.busy;

  const save = () =>
    edits.apply([
      {
        op: "updateNode",
        key: node.key,
        node: {
          key: node.key,
          type: node.type,
          title: title.trim(),
          note: note.trim(),
          color: color.trim(),
          url: node.url,
        },
      },
    ]);
  const remove = async () => {
    if ((await edits.apply([{ op: "removeNode", key: node.key }])) === "") edits.onDeselect();
  };

  return (
    <div className="pr-map-form">
      <TextField label={W.nodeTitleField} value={title} onChange={setTitle} />
      <TextArea label={W.nodeNoteField} value={note} onChange={setNote} rows={2} />
      <TextField
        label={W.colourField}
        value={color}
        onChange={setColor}
        help={W.colourHelp}
        error={colourOk ? undefined : W.badColour}
      />
      <div className="pr-map-actions">
        <Button size="small" variant="primary" disabled={!canSave} onPress={() => void save()}>
          {W.saveNode}
        </Button>
        <Button
          size="small"
          variant="dangerQuiet"
          disabled={edits.busy}
          onPress={() => void remove()}
        >
          {W.removeNode}
        </Button>
      </div>
    </div>
  );
}

/** Edits to a selected connection: remove or hide it, dismiss a vanished one, and its note. */
export function EdgeEdit({ edge, edits }: { edge: MapGraphEdge; edits: InspectorEdits }) {
  const e = toEdge(edge);
  if (edge.vanished)
    return (
      <div className="pr-map-edit">
        <Button
          size="small"
          disabled={edits.busy}
          onPress={() => void edits.apply([{ op: "dismissEdge", edge: e }])}
        >
          {W.dismissConnection}
        </Button>
      </div>
    );
  const removeOp: MapOp = edge.manual
    ? { op: "removeEdge", edge: e }
    : { op: "excludeEdge", edge: e };
  const removeLabel = edge.manual ? W.removeConnection : W.hideConnection;
  return (
    <div className="pr-map-edit">
      <Button
        size="small"
        variant="dangerQuiet"
        disabled={edits.busy}
        onPress={async () => {
          if ((await edits.apply([removeOp])) === "") edits.onDeselect();
        }}
      >
        {removeLabel}
      </Button>
      <EdgeNoteForm key={edgeId(edge)} edge={edge} edits={edits} />
    </div>
  );
}

function EdgeNoteForm({ edge, edits }: { edge: MapGraphEdge; edits: InspectorEdits }) {
  const [text, setText] = useState(edge.label);
  return (
    <div className="pr-map-form">
      <TextField
        label={W.connectionNoteField}
        value={text}
        onChange={setText}
        disabled={edits.busy}
      />
      <div className="pr-map-actions">
        <Button
          size="small"
          disabled={edits.busy}
          onPress={() =>
            void edits.apply([{ op: "annotateEdge", edge: toEdge(edge), text: text.trim() }])
          }
        >
          {W.saveNote}
        </Button>
      </div>
    </div>
  );
}

/** The connections the author hid, each with Restore. */
export function HiddenConnections({
  excluded,
  titleOf,
  edits,
}: {
  excluded: MapEdge[];
  titleOf(key: string): string;
  edits: InspectorEdits;
}) {
  if (excluded.length === 0) return null;
  return (
    <>
      <Divider title={W.hiddenTitle} as="h3" />
      <ul className="pr-map-hidden" aria-label={W.hiddenTitle}>
        {excluded.map((e) => (
          <li key={`${e.from}|${e.to}|${e.kind}`} className="pr-map-hidden-row">
            <span className="pr-map-hidden-kind">{W.kindNames[e.kind]}</span>
            <p className="pr-map-break">{W.endpoints(titleOf(e.from), titleOf(e.to))}</p>
            <Button
              size="small"
              disabled={edits.busy}
              onPress={() => void edits.apply([{ op: "restoreEdge", edge: toEdge(e) }])}
            >
              {W.restore}
            </Button>
          </li>
        ))}
      </ul>
    </>
  );
}
