import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import {
  errorText,
  type Account,
  type Bridge,
  type LibraryStatus,
  type SavedItem,
  type SavedItemSummary,
} from "@pressroom/bridge";
import { useCommands } from "@pressroom/commands";
import type { LibraryFilter } from "../shell/nav";
import { PageHeader } from "../shell/PageHeader";
import { usePublishLibraryCounts, type LibraryCounts } from "./counts";
import { CopyBadge, HnMarker, whenText } from "./badges";
import { LibrarySetup } from "./LibrarySetup";
import { RepositoryPicker } from "./RepositoryPicker";
import { SavedItemView } from "./SavedItemView";
import { libraryChanged } from "./changed";
import { SkelRows, SkelSplit } from "../loading";

export interface LibraryScreenProps {
  bridge: Bridge;
  accounts: Account[];
  /** Which items to list; the sidebar sets it. Undefined = all. */
  filter?: LibraryFilter;
  /** The item open; undefined = none. */
  itemId?: string;
  /** Open an item, or the list (undefined). */
  onOpen(itemId: string | undefined): void;
}

const FILTERS: Record<LibraryFilter, (x: SavedItemSummary) => boolean> = {
  highlights: (x) => x.highlights > 0,
  discussion: (x) => !!x.discussion,
  nocopy: (x) => x.copy === "none",
  hn: (x) => !!x.discussion,
  other: (x) => !x.discussion,
};

const countsOf = (items: SavedItemSummary[]): LibraryCounts => ({
  all: items.length,
  highlights: items.filter(FILTERS.highlights).length,
  discussion: items.filter(FILTERS.discussion).length,
  nocopy: items.filter(FILTERS.nocopy).length,
  hn: items.filter(FILTERS.hn).length,
  other: items.filter(FILTERS.other).length,
});

/** True when the text is plausibly a web link; the core does the real check. */
/** A modal takes focus when it opens, so Escape reaches it. */
const focusDialog = (el: HTMLElement | null) => el?.focus();
const looksLikeLink = (s: string) => /^https?:\/\/\S+\.\S+/i.test(s.trim());

/** Saved links: save one, browse them, open one. Account-wide, not per site. */
export function LibraryScreen({ bridge, accounts, itemId, filter, onOpen }: LibraryScreenProps) {
  const online = useOnline();
  const [status, setStatus] = useState<LibraryStatus | null>(null);
  const [items, setItems] = useState<SavedItemSummary[] | null>(null);
  const [item, setItem] = useState<SavedItem | null>(null);
  const [url, setUrl] = useState("");
  const [note, setNote] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [linkError, setLinkError] = useState("");
  const [query, setQuery] = useState("");
  const [saved, setSaved] = useState("");
  const searchRef = useRef<HTMLInputElement>(null);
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
    bridge.getSaved(itemId).then(
      (x) => live && setItem(x),
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, itemId, status]);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    const rows = (items ?? []).filter(
      (x) =>
        (!filter || FILTERS[filter](x)) &&
        (!q || `${x.title} ${x.site} ${x.note}`.toLowerCase().includes(q)),
    );
    return newest ? rows : [...rows].reverse();
  }, [items, filter, newest, query]);
  // A list with nothing open opens its first item, so the right side is never an empty panel.
  useEffect(() => {
    if (!itemId && shown.length > 0) onOpen(shown[0].id);
  }, [itemId, shown, onOpen]);
  usePublishLibraryCounts(items ? countsOf(items) : null);
  useCommands([
    {
      id: "library.search",
      title: "Search the Library",
      keys: "$mod+f",
      run: () => searchRef.current?.focus(),
    },
  ]);

  if (!status)
    return error ? <p className="pr-status">{error}</p> : <SkelSplit label="Loading the Library" />;
  if (!status.set) {
    return (
      <LibrarySetup
        bridge={bridge}
        accounts={accounts}
        onSet={(s) => {
          setStatus(s);
          void reload();
        }}
      />
    );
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
      libraryChanged();
      setUrl("");
      setNote("");
      await reload();
      setSaved(`Saved “${saved.title}”.`);
      onOpen(saved.id);
    } catch (e) {
      setError(explain(e, "Saving a link"));
    } finally {
      setSaving(false);
    }
  };

  return (
    <section aria-label="Library" className="lib">
      <PageHeader
        title="Library"
        info={<span className="pr-header-note">{items?.length ?? 0} saved</span>}
        actions={
          <span className="lib-hseg" role="group" aria-label="Order">
            <button type="button" aria-pressed={newest} onClick={() => setNewest(true)}>
              Newest
            </button>
            <button type="button" aria-pressed={!newest} onClick={() => setNewest(false)}>
              Oldest
            </button>
          </span>
        }
      />
      <form
        className="lib-save"
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          if (url.trim() && !saving) void save();
        }}
      >
        <label className={`lib-fld lib-url${linkError ? " err" : ""}`}>
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1" />
            <path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />
          </svg>
          <span className="lib-vh">Link</span>
          <input
            type="url"
            value={url}
            onChange={(e) => {
              setUrl(e.target.value);
              setLinkError("");
              setSaved("");
            }}
            placeholder="Paste a link, e.g. a Hacker News item"
            aria-invalid={!!linkError}
            spellCheck={false}
          />
        </label>
        <label className="lib-fld lib-note">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 20h4L19 9l-4-4L4 16z" />
          </svg>
          <span className="lib-vh">Note (optional)</span>
          <input
            value={note}
            onChange={(e) => setNote(e.target.value)}
            placeholder="Why it caught your eye (optional)"
          />
        </label>
        <button type="submit" className="lib-savebtn" disabled={saving || !url.trim() || !online}>
          {saving ? (
            "Saving…"
          ) : (
            <>
              Save <kbd aria-hidden="true">↵</kbd>
            </>
          )}
        </button>
        {linkError && (
          <p role="alert" className="lib-msg err">
            {linkError}
          </p>
        )}
        {saved && !linkError && (
          <p role="status" className="lib-msg ok">
            {saved}
          </p>
        )}
        <OfflineNote online={online} needs="Saving a link" />
      </form>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {!status.repoUrl && !attaching && (
        <p className="lib-sync" role="status">
          <span>
            Saved on this device only. Sync with a repository to have your library on every device.
          </span>
          <button type="button" className="lib-btn" onClick={() => setAttaching(true)}>
            Sync with a repository…
          </button>
        </p>
      )}
      {!status.repoUrl && attaching && (
        <div
          className="rp-scrim"
          onMouseDown={(e) => e.target === e.currentTarget && setAttaching(false)}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="lib-attach-t"
            className="rp-dialog rp-pick"
            tabIndex={-1}
            ref={focusDialog}
            onKeyDown={(e) => e.key === "Escape" && setAttaching(false)}
          >
            <div className="rp-ph">
              <h3 id="lib-attach-t">Pick a repository</h3>
              <button
                type="button"
                className="ctl-btn sm icon"
                aria-label="Close"
                onClick={() => setAttaching(false)}
              >
                ×
              </button>
            </div>
            <p className="pr-muted" style={{ margin: 0 }}>
              An empty repository is fine, or one without a <code>saved/</code> folder. Your saved
              items are added to it; nothing else in it changes.
            </p>
            <RepositoryPicker
              bridge={bridge}
              accounts={accounts}
              confirmLabel="Sync library"
              busyLabel="Syncing…"
              onConfirm={async (c) => {
                setStatus(await bridge.attachLibrary(c.url, c.branch, c.accountId));
                setAttaching(false);
              }}
              onCancel={() => setAttaching(false)}
            />
          </div>
        </div>
      )}

      <div className="lib-split">
        <div className="lib-panel lib-list">
          <div className="lib-lh">
            <label className="lib-search">
              <svg viewBox="0 0 16 16" aria-hidden="true">
                <circle cx="7" cy="7" r="4.5" />
                <path d="m10.5 10.5 3 3" />
              </svg>
              <span className="lib-vh">Search saved items</span>
              <input
                ref={searchRef}
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Search titles and notes"
              />
              <kbd aria-hidden="true">⌘F</kbd>
            </label>
            <span className="lib-lcount">
              {shown.length} {newest ? "newest first" : "oldest first"}
            </span>
          </div>
          {items === null ? (
            <SkelRows n={6} tile card label="Loading saved items" />
          ) : items.length === 0 ? (
            <div className="lib-empty">
              <h2>Nothing saved yet</h2>
              <p>
                Paste a link above when something catches your eye. Later, press <kbd>⌘⇧K</kbd> in
                any post to link or quote it.
              </p>
            </div>
          ) : shown.length === 0 ? (
            <p className="pr-muted lib-none">Nothing matches this filter.</p>
          ) : (
            <ul aria-label="Saved items" className="lib-rows">
              {shown.map((x) => (
                <li key={x.id}>
                  <button
                    type="button"
                    className={`lib-row${x.id === itemId ? " on" : ""}`}
                    aria-current={x.id === itemId ? "page" : undefined}
                    onClick={() => onOpen(x.id)}
                  >
                    <span className="lib-t">{x.title}</span>
                    <span className="lib-meta">
                      <span>{x.site}</span>
                      <HnMarker item={x} />
                      <span>· {whenText(x.saved)}</span>
                      <span className="lib-grow" />
                      {x.highlights > 0 && (
                        <span
                          className="lib-hlc"
                          aria-label={`${x.highlights} ${x.highlights === 1 ? "highlight" : "highlights"}`}
                        >
                          ✎ {x.highlights}
                        </span>
                      )}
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
              key={item.id}
              bridge={bridge}
              item={item}
              onChange={(x) => {
                setItem(x);
                void reload();
              }}
              onDeleted={() => {
                setItem(null);
                void reload();
                onOpen(undefined);
              }}
              onOpenUrl={(u) => void bridge.openUrl(u).catch(() => {})}
            />
          ) : (
            <p className="pr-muted lib-none">
              {items?.length ? "Choose an item to read its copy, note and highlights." : ""}
            </p>
          )}
        </div>
      </div>
    </section>
  );
}
