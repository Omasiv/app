import { Dialog, Notice } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type MapGraph,
  type MapGraphNode,
  type MapScope,
} from "@pressroom/bridge";
import { useEffect, useState } from "react";
import { loadCandidates } from "./candidates";
import { ItemSearch } from "./ItemSearch";
import type { MapCandidate } from "./mapOps";
import { MAP_WORDS as W } from "./words";

export interface RelinkDialogProps {
  bridge: Bridge;
  scope: MapScope;
  graph: MapGraph;
  /** The missing entry node being re-linked; null closes the dialog. */
  node: MapGraphNode | null;
  onClose(): void;
  /** Re-links the node to the chosen entry. Resolves "" when done, else why not. */
  onPick(entry: MapCandidate): Promise<string>;
}

/** Chooses the entry a missing entry node should stand for now, by the same search as Add node. */
export function RelinkDialog({ bridge, scope, graph, node, onClose, onPick }: RelinkDialogProps) {
  const open = node !== null;
  const [entries, setEntries] = useState<MapCandidate[] | null>(null);
  const [loadError, setLoadError] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!open) return;
    setEntries(null);
    setLoadError("");
    setError("");
    setBusy(false);
    let live = true;
    loadCandidates(bridge, scope, graph).then(
      (list) => live && setEntries(list.filter((c) => c.type === "entry")),
      (e: unknown) => live && setLoadError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, scope, graph, open]);

  const pick = async (c: MapCandidate) => {
    setBusy(true);
    setError("");
    const failure = await onPick(c);
    setBusy(false);
    if (failure) setError(failure);
    else onClose();
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => !o && onClose()}
      title={W.relinkTitle}
      description={W.relinkDescription}
      width={560}
    >
      {open && (
        <div className="pr-map-form">
          {error && <Notice kind="error">{error}</Notice>}
          {loadError && <Notice kind="error">{loadError}</Notice>}
          {!entries && !loadError && <p className="pr-status">{W.loadingLibrary}</p>}
          {entries && <ItemSearch items={entries} busy={busy} onPick={(c) => void pick(c)} />}
        </div>
      )}
    </Dialog>
  );
}
