import { useCallback, useEffect, useMemo, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { errorText, type Account, type Bridge, type LibraryStatus, type SavedItem, type SavedItemSummary } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { CopyBadge, HnMarker, whenText } from "./badges";
import { LibrarySetup } from "./LibrarySetup";
import { RepositoryPicker } from "./RepositoryPicker";
import { SavedItemView } from "./SavedItemView";

export interface LibraryScreenProps {
  bridge: Bridge;
  accounts: Account[];
  /** The item open; undefined = none. */
  itemId?: string;
  /** Open an item, or the list (undefined). */
  onOpen(itemId: string | undefined): void;
}

type Filter = "all" | "highlights" | "discussion" | "nocopy";
const FILTERS: { id: Filter; label: string; test: (x: SavedItemSummary) => boolean }[] = [
  { id: "all", label: "All saved", test: () => true },
  { id: "highlights", label: "With highlights", test: (x) => x.highlights > 0 },
  { id: "discussion", label: "Has a discussion", test: (x) => !!x.discussion },
  { id: "nocopy", label: "No saved copy", test: (x) => x.copy === "none" },
];

/** True when the text is plausibly a web link; the core does the real check. */
const looksLikeLink = (s: string) => /^https?:\/\/\S+\.\S+/i.test(s.trim());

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
  const [linkError, setLinkError] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const [newest, setNewest] = useState(true);
  const [attaching, setAttaching] = useState(false);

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

  const shown = useMemo(() => {
    const test = FILTERS.find((f) => f.id === filter)!.test;
    const rows = (items ?? []).filter(test);
    return newest ? rows : [...rows].reverse();
  }, [items, filter, newest]);

  if (!status) return <p className="pr-status">{error || "Loading…"}</p>;
  if (!status.set) {
    return <LibrarySetup bridge={bridge} accounts={accounts} onSet={(s) => { setStatus(s); void reload(); }} />;
  }

  const save = async () => {
    setError("");
    if (!looksLikeLink(url)) {
      setLinkError("That doesn't look like a link. Links start with https://");
      return;
    }
    setLinkError("");
    setSaving(true);
    try {
      const saved = await bridge.saveItem({ url: url.trim(), note: note.trim() || undefined });
      setUrl("");
      setNote("");
      await reload();
      onOpen(saved.id);
    } catch (e) {
      setError(explain(e, "Saving a link"));
    } finally {
      setSaving(false);
    }
  };
  const count = (f: Filter) => (items ?? []).filter(FILTERS.find((x) => x.id === f)!.test).length;

  return (
    <section aria-label="Library" className="lib">
      <PageHeader title="Library" info={<span className="pr-header-note">{items?.length ?? 0} saved</span>} />
      <div className="lib-bar">
        <div className="lib-seg" role="group" aria-label="Filter">
          {FILTERS.map((f) => (
            <button key={f.id} type="button" aria-pressed={filter === f.id} onClick={() => setFilter(f.id)}>
              {f.label} <span className="c">{count(f.id)}</span>
            </button>
          ))}
        </div>
        <label className="lib-sort">
          Sort
          <select value={newest ? "new" : "old"} onChange={(e) => setNewest(e.target.value === "new")}>
            <option value="new">Newest first</option>
            <option value="old">Oldest first</option>
          </select>
        </label>
      </div>

      <form className="lib-save" noValidate onSubmit={(e) => { e.preventDefault(); if (url.trim() && !saving) void save(); }}>
        <label className={`lib-fld lib-url${linkError ? " err" : ""}`}>
          <span className="lib-vh">Link</span>
          <input type="url" value={url} onChange={(e) => { setUrl(e.target.value); setLinkError(""); }} placeholder="Paste a link" aria-invalid={!!linkError} spellCheck={false} />
        </label>
        <label className="lib-fld lib-note">
          <span className="lib-vh">Note (optional)</span>
          <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="Note" />
        </label>
        <button type="submit" className="lib-savebtn" disabled={saving || !url.trim() || !online}>{saving ? "Saving…" : "Save"}</button>
        {linkError && <p role="alert" className="lib-msg err">{linkError}</p>}
        <OfflineNote online={online} needs="Saving a link" />
      </form>
      {error && <p role="alert" className="pr-error">{error}</p>}
      {!status.repoUrl && !attaching && (
        <p className="lib-sync" role="status">
          <span>Saved on this device only. Sync with a repository to have your library on every device.</span>
          <button type="button" className="lib-btn" onClick={() => setAttaching(true)}>Sync with a repository…</button>
        </p>
      )}
      {!status.repoUrl && attaching && (
        <div className="lib-attach">
          <p className="pr-muted">Pick an empty repository, or one without a <code>saved/</code> folder. Your saved items are added to it; nothing else in it changes.</p>
          <RepositoryPicker
            bridge={bridge} accounts={accounts} confirmLabel="Sync library" busyLabel="Syncing…"
            onConfirm={async (c) => { setStatus(await bridge.attachLibrary(c.url, c.branch, c.accountId)); setAttaching(false); }}
            onCancel={() => setAttaching(false)}
          />
        </div>
      )}

      <div className="lib-split">
        <div className="lib-panel lib-list">
          {items === null ? (
            <p className="pr-status">Loading saved items…</p>
          ) : items.length === 0 ? (
            <div className="lib-empty">
              <h2>Nothing saved yet</h2>
              <p>Paste a link above when something catches your eye. Later, press <kbd>⌘⇧K</kbd> in any post to link or quote it.</p>
            </div>
          ) : shown.length === 0 ? (
            <p className="pr-muted lib-none">Nothing matches this filter.</p>
          ) : (
            <ul aria-label="Saved items" className="lib-rows">
              {shown.map((x) => (
                <li key={x.id}>
                  <button type="button" className={`lib-row${x.id === itemId ? " on" : ""}`} aria-current={x.id === itemId ? "page" : undefined} onClick={() => onOpen(x.id)}>
                    <span className="lib-t">{x.title}</span>
                    <span className="lib-meta">
                      <span>{x.site}</span>
                      <HnMarker item={x} />
                      <span>· {whenText(x.saved)}</span>
                      {x.highlights > 0 && <span className="lib-hlc">{x.highlights} {x.highlights === 1 ? "highlight" : "highlights"}</span>}
                      <CopyBadge copy={x.copy} />
                    </span>
                    {x.note && <span className="lib-note-line">“{x.note}”</span>}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>

        <div className="lib-panel lib-detail">
          {item ? (
            <SavedItemView
              key={item.id} bridge={bridge} item={item}
              onChange={(x) => { setItem(x); void reload(); }}
              onDeleted={() => { setItem(null); void reload(); onOpen(undefined); }}
              onOpenUrl={(u) => void bridge.openUrl(u).catch(() => {})}
            />
          ) : (
            <p className="pr-muted lib-none">{items?.length ? "Choose an item to read its copy, note and highlights." : ""}</p>
          )}
        </div>
      </div>
    </section>
  );
}
