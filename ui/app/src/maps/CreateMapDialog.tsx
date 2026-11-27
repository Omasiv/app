import { Button, Checkbox, Chip, Dialog, Notice, TextArea, TextField } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type Collection,
  type MapCreate,
  type SiteSummary,
} from "@pressroom/bridge";
import { useEffect, useState } from "react";
import { MAP_WORDS as W } from "./words";

export interface CreateMapDialogProps {
  bridge: Bridge;
  sites: SiteSummary[];
  open: boolean;
  onClose(): void;
  /** The map is made; open it. */
  onCreated(id: string): void;
}

/** The new-map dialog: a title, a purpose and what discovery scans. */
export function CreateMapDialog({ bridge, sites, open, onClose, onCreated }: CreateMapDialogProps) {
  const [title, setTitle] = useState("");
  const [purpose, setPurpose] = useState("");
  const [siteIds, setSiteIds] = useState<string[]>([]);
  const [collections, setCollections] = useState<Record<string, string[]>>({});
  const [schemas, setSchemas] = useState<Record<string, Collection[]>>({});
  const [notes, setNotes] = useState(false);
  const [saved, setSaved] = useState(false);
  const [tags, setTags] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  // Each open starts from a blank form.
  useEffect(() => {
    if (!open) return;
    setTitle("");
    setPurpose("");
    setSiteIds([]);
    setCollections({});
    setNotes(false);
    setSaved(false);
    setTags("");
    setError("");
    setBusy(false);
  }, [open]);

  // The collections of each picked site, read once.
  useEffect(() => {
    if (!open) return;
    for (const id of siteIds) {
      if (schemas[id]) continue;
      void bridge.getSchema(id).then(
        (s) => setSchemas((all) => ({ ...all, [id]: s.collections })),
        () => setSchemas((all) => ({ ...all, [id]: [] })),
      );
    }
  }, [bridge, open, siteIds, schemas]);

  const toggle = (list: string[], value: string) =>
    list.includes(value) ? list.filter((x) => x !== value) : [...list, value];

  const create = async () => {
    const input: MapCreate = {
      title: title.trim(),
      purpose: purpose.trim(),
      scope: {
        sites: siteIds.map((siteId) => ({ siteId, collections: collections[siteId] ?? [] })),
        library: { notes, saved },
        tags: tags
          .split(",")
          .map((t) => t.trim())
          .filter(Boolean),
        seeds: [],
      },
    };
    setBusy(true);
    setError("");
    try {
      const map = await bridge.createMap(input);
      // Success navigates away, so busy stays set: only a failure reopens the form.
      onCreated(map.id);
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => !o && onClose()}
      title={W.dialogTitle}
      description={W.dialogDescription}
      width={560}
      actions={
        <>
          <Button onPress={onClose}>{W.cancel}</Button>
          <Button variant="primary" disabled={!title.trim() || busy} onPress={() => void create()}>
            {W.createMap}
          </Button>
        </>
      }
    >
      {open && (
        <form
          className="pr-map-form"
          onSubmit={(e) => {
            e.preventDefault();
            if (title.trim() && !busy) void create();
          }}
        >
          {error && <Notice kind="error">{error}</Notice>}
          <TextField label={W.titleField} value={title} onChange={setTitle} />
          <TextArea
            label={W.purposeField}
            value={purpose}
            onChange={setPurpose}
            rows={2}
            placeholder={W.purposeHelp}
          />
          <div role="group" aria-label={W.sitesLabel} className="pr-map-scope">
            <p className="pr-map-label">{W.sitesLabel}</p>
            <p className="pr-map-help">{sites.length ? W.sitesHelp : W.noSites}</p>
            <div className="pr-map-chips">
              {sites.map((site) => (
                <Chip
                  key={site.id}
                  pressed={siteIds.includes(site.id)}
                  onPress={() => setSiteIds((ids) => toggle(ids, site.id))}
                >
                  {site.name}
                </Chip>
              ))}
            </div>
          </div>
          {siteIds.map((id) => {
            const site = sites.find((x) => x.id === id);
            const all = schemas[id];
            if (!site || !all?.length) return null;
            return (
              <div
                role="group"
                key={id}
                aria-label={W.collectionsLabel(site.name)}
                className="pr-map-scope"
              >
                <p className="pr-map-label">{W.collectionsLabel(site.name)}</p>
                <p className="pr-map-help">{W.collectionsHelp}</p>
                <div className="pr-map-chips">
                  {all.map((c) => (
                    <Chip
                      key={c.name}
                      pressed={(collections[id] ?? []).includes(c.name)}
                      onPress={() =>
                        setCollections((m) => ({
                          ...m,
                          [id]: toggle(m[id] ?? [], c.name),
                        }))
                      }
                    >
                      {c.label || c.name}
                    </Chip>
                  ))}
                </div>
              </div>
            );
          })}
          <div role="group" aria-label={W.libraryLabel} className="pr-map-scope">
            <p className="pr-map-label">{W.libraryLabel}</p>
            <p className="pr-map-help">{W.libraryHelp}</p>
            <Checkbox checked={notes} onChange={setNotes} label={W.notesArea} />
            <Checkbox checked={saved} onChange={setSaved} label={W.savedArea} />
          </div>
          <TextField label={W.tagsField} value={tags} onChange={setTags} help={W.tagsHelp} />
        </form>
      )}
    </Dialog>
  );
}
