import {
  Button,
  Dialog,
  Divider,
  Notice,
  Segmented,
  TextArea,
  TextField,
} from "@omasiv/components";
import { errorText, type Bridge, type MapGraph, type MapNode, type MapScope } from "@omasiv/bridge";
import { useEffect, useState } from "react";
import { loadCandidates } from "./candidates";
import { ItemSearch } from "./ItemSearch";
import { planNode, webAddress, type MapCandidate } from "./mapOps";
import { MAP_WORDS as W } from "./words";

export interface AddNodeDialogProps {
  bridge: Bridge;
  scope: MapScope;
  graph: MapGraph;
  open: boolean;
  onClose(): void;
  /** Adds the node. Resolves "" when it was added, else why not; the dialog stays open then. */
  onAdd(node: MapNode): Promise<string>;
  /** Where the dialog starts: a planned idea, or the Library narrowed to one kind (or a link). */
  start?: AddStart;
  /** Closes this dialog and opens the map's scope, to choose sites. */
  onEditScope?(): void;
}

type Mode = "plan" | "library";

/** What the toolbox's add menu asks for. */
export type AddStart =
  { mode: "plan" } | { mode: "library"; type?: "entry" | "note" | "saved" | "url" };

/** Adds a planned idea, or a note, saved item, entry or link found by search. */
export function AddNodeDialog({
  bridge,
  scope,
  graph,
  open,
  onClose,
  onAdd,
  start = { mode: "plan" },
  onEditScope,
}: AddNodeDialogProps) {
  const only = start.mode === "library" ? start.type : undefined;
  // Entries come only from the map's sites, so with none the entry list is empty.
  const noSites = scope.sites.length === 0;
  const entriesWanted = only === undefined || only === "entry";
  const [mode, setMode] = useState<Mode>(start.mode);
  const [title, setTitle] = useState("");
  const [note, setNote] = useState("");
  const [address, setAddress] = useState("");
  const [addressError, setAddressError] = useState("");
  const [items, setItems] = useState<MapCandidate[] | null>(null);
  const [loadError, setLoadError] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  // Each open starts from a blank form, with the library not yet read.
  useEffect(() => {
    if (!open) return;
    setMode(start.mode);
    setTitle("");
    setNote("");
    setAddress("");
    setAddressError("");
    setItems(null);
    setLoadError("");
    setError("");
    setBusy(false);
    // A new open starts from `start`; a change to it while open is not a new open.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  useEffect(() => {
    if (!open || mode !== "library" || items) return;
    let live = true;
    loadCandidates(bridge, scope, graph).then(
      (list) => live && setItems(list),
      (e: unknown) => live && setLoadError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, scope, graph, open, mode, items]);

  const submit = async (node: MapNode) => {
    setBusy(true);
    setError("");
    const failure = await onAdd(node);
    setBusy(false);
    if (failure) setError(failure);
    else onClose();
  };

  const addLink = () => {
    const web = webAddress(address);
    if (!web) {
      setAddressError(W.badUrl);
      return;
    }
    setAddressError("");
    void submit({ key: web.key, type: "url", title: web.url, note: "", color: "", url: web.url });
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => !o && onClose()}
      title={W.addDialogTitle}
      description={only === undefined ? W.addDialogDescription : undefined}
      width={560}
    >
      {open && (
        <div className="pr-map-form">
          {error && <Notice kind="error">{error}</Notice>}
          {only === undefined && (
            <Segmented<Mode>
              label={W.addDialogTitle}
              value={mode}
              onChange={setMode}
              compact
              fill
              options={[
                { value: "plan", label: W.modePlan },
                { value: "library", label: W.modeLibrary },
              ]}
            />
          )}
          {mode === "plan" ? (
            <>
              <TextField label={W.titleField} value={title} onChange={setTitle} />
              <TextArea
                label={W.planNoteField}
                value={note}
                onChange={setNote}
                rows={2}
                placeholder={W.planNoteHelp}
              />
              <div className="pr-map-actions">
                <Button
                  variant="primary"
                  disabled={!title.trim() || busy}
                  onPress={() => void submit(planNode(title, note))}
                >
                  {W.addPlan}
                </Button>
              </div>
            </>
          ) : (
            <>
              {only !== "url" && loadError && <Notice kind="error">{loadError}</Notice>}
              {only !== "url" && !items && !loadError && (
                <p className="pr-status">{W.loadingLibrary}</p>
              )}
              {only !== "url" && items && (
                <ItemSearch
                  items={only ? items.filter((c) => c.type === only) : items}
                  busy={busy}
                  onPick={(c) => void submit(c.node)}
                  help={noSites && entriesWanted ? W.noSitesHelp : undefined}
                />
              )}
              {noSites && entriesWanted && onEditScope && items && (
                <div className="pr-map-actions">
                  <Button variant="link" size="small" onPress={onEditScope}>
                    {W.chooseSites}
                  </Button>
                </div>
              )}
              {(only === undefined || only === "url") && (
                <>
                  {only === undefined && <Divider title={W.orLink} as="h3" />}
                  <TextField
                    label={W.urlField}
                    type="url"
                    value={address}
                    onChange={setAddress}
                    help={W.urlHelp}
                    error={addressError || undefined}
                  />
                  <div className="pr-map-actions">
                    <Button variant="primary" disabled={!address.trim() || busy} onPress={addLink}>
                      {W.addLink}
                    </Button>
                  </div>
                </>
              )}
            </>
          )}
        </div>
      )}
    </Dialog>
  );
}
