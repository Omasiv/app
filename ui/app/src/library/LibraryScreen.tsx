import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { errorText, type Account, type Bridge, type LibraryStatus, type SavedItem, type SavedItemSummary } from "@pressroom/bridge";
import { LibrarySetup } from "./LibrarySetup";
import { SavedItemView } from "./SavedItemView";

export interface LibraryScreenProps {
  bridge: Bridge;
  accounts: Account[];
  /** The item open; undefined = none. */
  itemId?: string;
  /** Open an item, or the list (undefined). */
  onOpen(itemId: string | undefined): void;
}

/** Saved links: save one, browse them, open one. Account-wide, not per site. */
export function LibraryScreen({ bridge, accounts, itemId, onOpen }: LibraryScreenProps) {
  const online = useOnline();
  const [status, setStatus] = useState<LibraryStatus | null>(null);
  const [items, setItems] = useState<SavedItemSummary[] | null>(null);
  const [item, setItem] = useState<SavedItem | null>(null);
  const [url, setUrl] = useState("");
  const [note, setNote] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const reload = useCallback(async () => {
    try {
      setItems(await bridge.listSaved());
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge]);

  useEffect(() => {
    let live = true;
    bridge.getLibrary().then(
      (s) => {
        if (!live) return;
        setStatus(s);
        if (s.set) void reload();
      },
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, reload]);

  useEffect(() => {
    setItem(null);
    if (!itemId || !status?.set) return;
    let live = true;
    bridge.getSaved(itemId).then((x) => live && setItem(x), (e) => live && setError(errorText(e)));
    return () => {
      live = false;
    };
  }, [bridge, itemId, status]);

  if (!status) return <p className="pr-status">{error || "Loading…"}</p>;
  if (!status.set) {
    return <LibrarySetup bridge={bridge} accounts={accounts} onSet={(s) => { setStatus(s); void reload(); }} />;
  }

  const save = async () => {
    setError("");
    setSaving(true);
    try {
      await bridge.saveItem({ url: url.trim(), note: note.trim() || undefined });
      setUrl("");
      setNote("");
      await reload();
    } catch (e) {
      setError(explain(e, "Saving a link"));
    } finally {
      setSaving(false);
    }
  };

  return (
    <section aria-labelledby="pr-library-title" className="pr-library">
      <h1 id="pr-library-title">Library</h1>
      {error && <p role="alert" className="pr-error">{error}</p>}
      <form className="pr-card" onSubmit={(e) => { e.preventDefault(); if (url.trim() && !saving) void save(); }}>
        <label className="pr-field">
          <span>Link</span>
          <input type="url" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://news.ycombinator.com/item?id=…" spellCheck={false} />
        </label>
        <label className="pr-field">
          <span>Note (optional)</span>
          <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="Why it caught your eye" />
        </label>
        <button type="submit" className="pr-primary" disabled={saving || !url.trim() || !online}>{saving ? "Saving…" : "Save"}</button>
        <OfflineNote online={online} needs="Saving a link" />
      </form>

      {items === null ? (
        <p className="pr-status">Loading saved items…</p>
      ) : items.length === 0 ? (
        <p className="pr-muted">Nothing saved yet.</p>
      ) : (
        <ul aria-label="Saved items" className="pr-saved-list">
          {items.map((x) => (
            <li key={x.id}>
              <button type="button" aria-current={x.id === itemId ? "page" : undefined} onClick={() => onOpen(x.id)}>
                <span>{x.title}</span> <small className="pr-muted">{x.site}{x.discussion ? " · HN" : ""}</small>
                {x.note && <small className="pr-muted"> — {x.note}</small>}
              </button>
            </li>
          ))}
        </ul>
      )}

      {item && (
        <SavedItemView
          key={item.id} bridge={bridge} item={item}
          onChange={(x) => { setItem(x); void reload(); }}
          onDeleted={() => { setItem(null); void reload(); onOpen(undefined); }}
          onOpenUrl={(u) => void bridge.openUrl(u).catch(() => {})}
        />
      )}
    </section>
  );
}
