import { useCallback, useEffect, useMemo, useState } from "react";
import { errorText, type Bridge, type MediaItem, type MediaMetadata, type MediaPage } from "@pressroom/bridge";
import { Button, Card } from "@pressroom/components";
import { PageHeader } from "../shell/PageHeader";
import { MediaGrid } from "./MediaGrid";
import { MediaDetail } from "./MediaDetail";
import { AltTextEditor, FocalPointPicker } from "./MediaMetadataFields";

export interface MediaLibraryProps {
  bridge: Bridge;
  siteId: string;
  /** Changes after each background sync: the list reloads. */
  generation?: number;
  /** A metadata save started or changed a draft. */
  onChanged?(): void;
}

const PAGE = 100;

/** The site's media: every image and file the entries use or could use, with what refers to it. */
export function MediaLibrary({ bridge, siteId, generation = 0, onChanged }: MediaLibraryProps) {
  const [items, setItems] = useState<MediaItem[]>([]);
  const [page, setPage] = useState<Pick<MediaPage, "nextCursor" | "targetStatuses" | "usageIncomplete"> | null>(null);
  const [error, setError] = useState("");
  const [kind, setKind] = useState("");
  const [unusedOnly, setUnusedOnly] = useState(false);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);

  useEffect(() => {
    let live = true;
    setError("");
    setPage(null);
    bridge.listMedia(siteId, { kind: kind || undefined, limit: PAGE }).then(
      (p) => {
        if (!live) return;
        setItems(p.items);
        setPage(p);
      },
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, kind, generation]);

  const more = async () => {
    if (!page?.nextCursor) return;
    setLoadingMore(true);
    try {
      const p = await bridge.listMedia(siteId, { kind: kind || undefined, limit: PAGE, cursor: page.nextCursor });
      setItems((all) => [...all, ...p.items]);
      setPage(p);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setLoadingMore(false);
    }
  };

  const shown = useMemo(() => (unusedOnly ? items.filter((i) => i.usage.length === 0) : items), [items, unusedOnly]);
  const selected = items.find((i) => i.id === selectedId) ?? null;
  const kinds = useMemo(() => [...new Set(items.map((i) => i.kind))].sort(), [items]);

  return (
    <section aria-label="Media library" className="pr-media">
      <PageHeader title="Media" info={page && <span className="pr-header-note">{items.length.toLocaleString("en-US")}{page.nextCursor ? "+" : ""} {items.length === 1 ? "file" : "files"}</span>} />
      {error && <p role="alert" className="pr-error">{error}</p>}
      {!page && !error && <p role="status" className="pr-status">Loading media…</p>}
      {page && (
        <div className={selected ? "pr-list-layout pr-list-with-detail" : "pr-list-layout"}>
          <div>
            <div className="pr-row pr-filters">
              <label className="pr-field">
                <span>Kind</span>
                <select value={kind} onChange={(e) => { setKind(e.target.value); setSelectedId(null); }}>
                  <option value="">All</option>
                  {[...new Set([kind, ...kinds].filter(Boolean))].map((k) => <option key={k} value={k}>{k}</option>)}
                </select>
              </label>
              <label><input type="checkbox" checked={unusedOnly} onChange={(e) => setUnusedOnly(e.target.checked)} /> Not used anywhere</label>
            </div>
            {shown.length === 0 ? <p className="pr-empty">{items.length === 0 ? "No media yet. Paste or drop an image into an entry to add one." : "Nothing matches."}</p> : (
              <MediaGrid items={shown} onSelect={(item) => setSelectedId(item.id === selectedId ? null : item.id)} />
            )}
            {page.nextCursor && <Button onPress={() => void more()} disabled={loadingMore}>{loadingMore ? "Loading…" : "Show more"}</Button>}
          </div>
          {selected && (
            <MediaPanel
              key={selected.id} bridge={bridge} siteId={siteId} item={selected} page={page}
              onSaved={(next) => {
                setItems((all) => all.map((i) => (i.id === next.id ? next : i)));
                onChanged?.();
              }}
              onClose={() => setSelectedId(null)}
            />
          )}
        </div>
      )}
    </section>
  );
}

function MediaPanel({ bridge, siteId, item, page, onSaved, onClose }: {
  bridge: Bridge; siteId: string; item: MediaItem;
  page: Pick<MediaPage, "targetStatuses" | "usageIncomplete">;
  onSaved(next: MediaItem): void; onClose(): void;
}) {
  const [meta, setMeta] = useState<MediaMetadata>(item.metadata);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const dirty = JSON.stringify(meta) !== JSON.stringify(item.metadata);

  const save = useCallback(async () => {
    setSaving(true);
    setError("");
    try {
      const d = await bridge.saveMediaMetadata(siteId, { id: item.id, base: item.metadataBase, owner: item.metadataOwner, metadata: meta });
      onSaved({ ...item, metadata: meta, metadataBase: d.rev, metadataOwner: d.name });
    } catch (e) {
      setError(errorText(e));
    } finally {
      setSaving(false);
    }
  }, [bridge, siteId, item, meta, onSaved]);

  return (
    <Card>
      <MediaDetail item={item} targetStatuses={page.targetStatuses} usageIncomplete={page.usageIncomplete} />
      <AltTextEditor value={meta.alt} onChange={(alt) => setMeta({ ...meta, alt })} />
      <FocalPointPicker value={meta.focal} onChange={(focal) => setMeta({ ...meta, focal })} />
      {error && <p role="alert" className="pr-error">{error}</p>}
      <div className="pr-row">
        <Button variant="primary" disabled={!dirty || saving} onPress={() => void save()}>{saving ? "Saving…" : "Save as draft"}</Button>
        <Button variant="ghost" onPress={onClose}>Close</Button>
      </div>
    </Card>
  );
}
