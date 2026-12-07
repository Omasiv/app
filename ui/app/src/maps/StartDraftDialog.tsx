import { Button, Dialog, Notice, Select } from "@omasiv/components";
import {
  errorText,
  type Bridge,
  type Collection,
  type MapGraphNode,
  type SiteSummary,
} from "@omasiv/bridge";
import { useEffect, useState } from "react";
import { MAP_WORDS as W } from "./words";

export interface StartDraftDialogProps {
  bridge: Bridge;
  sites: SiteSummary[];
  /** The planned idea the draft will become; null while the dialog is closed. */
  node: MapGraphNode | null;
  onClose(): void;
  /** The site and collection chosen: open a new draft for the idea there. */
  onChoose(siteId: string, collection: string): void;
}

/** Picks the site and collection a planned idea becomes a draft in. */
export function StartDraftDialog({
  bridge,
  sites,
  node,
  onClose,
  onChoose,
}: StartDraftDialogProps) {
  const open = node !== null;
  const [siteId, setSiteId] = useState("");
  const [collections, setCollections] = useState<Collection[]>([]);
  const [collection, setCollection] = useState("");
  const [error, setError] = useState("");

  // Each open starts at the first site.
  useEffect(() => {
    if (!open) return;
    setSiteId(sites[0]?.id ?? "");
    setError("");
  }, [open]);

  // The collections of the chosen site, read when it changes.
  useEffect(() => {
    if (!open || !siteId) return;
    let live = true;
    setCollections([]);
    setCollection("");
    bridge.getSchema(siteId).then(
      (s) => {
        if (!live) return;
        setCollections(s.collections);
        setCollection(s.collections[0]?.name ?? "");
      },
      (e: unknown) => {
        if (live) setError(errorText(e));
      },
    );
    return () => {
      live = false;
    };
  }, [bridge, open, siteId]);

  const choose = () => {
    if (collection) onChoose(siteId, collection);
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => !o && onClose()}
      title={W.startDraftTitle}
      description={W.startDraftHelp}
      width={480}
      actions={
        <>
          <Button onPress={onClose}>{W.cancel}</Button>
          <Button variant="primary" disabled={!collection} onPress={choose}>
            {W.startDraftGo}
          </Button>
        </>
      }
    >
      {open && (
        <form
          className="pr-map-draft-form"
          onSubmit={(e) => {
            e.preventDefault();
            choose();
          }}
        >
          {error && (
            <div className="pr-map-draft-error">
              <Notice kind="error">{error}</Notice>
            </div>
          )}
          <Select
            label={W.startDraftSite}
            value={siteId}
            onChange={setSiteId}
            options={sites.map((s) => ({ value: s.id, label: s.name }))}
          />
          <Select
            label={W.startDraftCollection}
            value={collection}
            onChange={setCollection}
            options={collections.map((c) => ({ value: c.name, label: c.label ?? c.name }))}
          />
        </form>
      )}
    </Dialog>
  );
}
