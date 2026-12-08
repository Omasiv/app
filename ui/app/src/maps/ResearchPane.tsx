import { useEffect, useMemo, useRef, useState } from "react";
import { Button, FullscreenIcon, IconButton, PlusIcon, Select } from "@omasiv/components";
import {
  PLAN_WORDS,
  RESEARCH_NOTE_SHORT,
  type PlanContext,
  type PlanResearchItem,
} from "./planDraft";
import { MapCanvas, type MapCanvasHandle } from "./MapCanvas";
import { MAP_DISPLAY_DEFAULTS } from "./mapDisplay";
import type { MapSelection } from "./mapFocus";
import { connectedPart } from "./researchMap";
import { MAP_WORDS } from "./words";
import { ResearchItemDialog } from "./ResearchItemDialog";
import type { Screen } from "../shell/nav";
import type { Bridge, MapGraphNode } from "@omasiv/bridge";

export interface ResearchPaneProps {
  bridge: Bridge;
  /** The node and its map, or null when the entry or draft is not on a map yet. */
  context: PlanContext | null;
  /** Says what to do when there is no map yet (shown instead of the map). */
  noMap: string;
  /** A line under the empty state, e.g. where a draft will be added. */
  note?: string;
  /** Opens a research item in its own screen. */
  /** Inserts a quote (Markdown) at the cursor of the entry being written. */
  onInsertQuote?(markdown: string): void;
  /** Opens a research item's own screen. */
  onOpenPage?(screen: Screen): void;
  /** Creates a map to put this on. Omitted when there is nothing to create. */
  onCreateMap?(): void;
  /** Opens the whole map in the Maps screen. */
  onOpenMap?(): void;
  /** Every map the entry is on. The picker shows whenever there is at least one. */
  mapChoices?: { id: string; title: string }[];
  /** The map the research shows, when there is a choice. */
  mapId?: string;
  onPickMap?(mapId: string): void;
}

/** What the detail under the map says about a node. */
function itemOf(node: MapGraphNode): PlanResearchItem {
  return {
    key: node.key,
    title: node.title || node.key,
    label: node.type === "plan" ? PLAN_WORDS.planLabel : MAP_WORDS.typeNames[node.type],
    missing: !!node.missing,
    note: node.note ?? "",
    url: node.url || undefined,
  };
}

/**
 * The map around this entry or draft, drawn in the editor's side pane: every node connected to it,
 * however many steps away. Select a node to see its note and open it. Research is never saved in
 * the file.
 */
export function ResearchPane({
  bridge,
  context,
  noMap,
  note,
  onInsertQuote,
  onOpenPage,
  onCreateMap,
  onOpenMap,
  mapChoices,
  mapId,
  onPickMap,
}: ResearchPaneProps) {
  const [selection, setSelection] = useState<MapSelection | null>(null);
  const [fullNote, setFullNote] = useState(false);
  const [viewing, setViewing] = useState<PlanResearchItem | null>(null);
  const part = useMemo(
    () => (context ? connectedPart(context.graph, context.key) : null),
    [context],
  );
  const canvas = useRef<MapCanvasHandle>(null);
  // Centre the entry or draft's own node when the pane opens and whenever the map changes. Keyed on
  // the part, so selecting or panning does not move the view back.
  useEffect(() => {
    if (context) canvas.current?.centerOnNode(context.key);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [part]);

  if (!context || !part) {
    return (
      <aside className="pr-research" aria-label={PLAN_WORDS.researchHeading}>
        <h3 className="pr-research-head">{PLAN_WORDS.researchHeading}</h3>
        <p className="pr-muted">{noMap}</p>
        {note && <p className="pr-muted">{note}</p>}
        {onCreateMap && (
          <Button size="small" variant="primary" onPress={onCreateMap}>
            {PLAN_WORDS.researchCreateMap}
          </Button>
        )}
      </aside>
    );
  }

  const chosen =
    selection?.kind === "node" ? part.nodes.find((n) => n.key === selection.key) : undefined;
  const item = chosen ? itemOf(chosen) : null;
  const long = !!item && item.note.length > RESEARCH_NOTE_SHORT;

  return (
    <aside className="pr-research" aria-label={PLAN_WORDS.researchHeading}>
      <div className="pr-research-top">
        <h3 className="pr-research-head">{PLAN_WORDS.researchHeading}</h3>
        <div className="pr-research-tools">
          {mapChoices && mapChoices.length > 0 && onPickMap && (
            <span className="pr-research-pick">
              <Select
                label={PLAN_WORDS.mapPick}
                hideLabel
                size="small"
                value={mapId ?? mapChoices[0]!.id}
                onChange={onPickMap}
                options={mapChoices.map((m) => ({ value: m.id, label: m.title }))}
              />
            </span>
          )}
          {onCreateMap && (
            <IconButton label={PLAN_WORDS.researchCreateMap} size="small" onPress={onCreateMap}>
              <PlusIcon size={15} />
            </IconButton>
          )}
          {onOpenMap && (
            <IconButton label={PLAN_WORDS.openMap} size="small" onPress={onOpenMap}>
              <FullscreenIcon size={15} />
            </IconButton>
          )}
        </div>
      </div>
      <div className="pr-research-map">
        <MapCanvas
          ref={canvas}
          nodes={part.nodes}
          edges={part.edges}
          positions={part.positions}
          selection={selection}
          onSelect={(s) => {
            setSelection(s);
            setFullNote(false);
          }}
          display={MAP_DISPLAY_DEFAULTS}
          fitSignal={1}
        />
      </div>
      {item && (
        // A floating pill over the map's foot: the selected node, its note, and its page if it has one.
        <div className="pr-research-pill" role="region" aria-label={item.title}>
          {!item.missing ? (
            <Button variant="link" size="small" onPress={() => setViewing(item)}>
              {item.title}
            </Button>
          ) : (
            <span className="pr-research-title">{item.title}</span>
          )}
          <small className="pr-muted">
            {item.label}
            {item.missing ? ` · ${PLAN_WORDS.missing}` : ""}
          </small>
          {item.note && (
            <>
              <p
                className={
                  fullNote || !long ? "pr-research-note pr-research-note-open" : "pr-research-note"
                }
              >
                {item.note}
              </p>
              {long && (
                <Button size="small" variant="link" onPress={() => setFullNote(!fullNote)}>
                  {fullNote ? PLAN_WORDS.hideNote : PLAN_WORDS.showNote}
                </Button>
              )}
            </>
          )}
        </div>
      )}
      <ResearchItemDialog
        bridge={bridge}
        item={viewing}
        onClose={() => setViewing(null)}
        onInsertQuote={onInsertQuote}
        onOpenPage={onOpenPage}
      />
    </aside>
  );
}
