import { Button, Dialog, Divider, Kbd, Notice } from "@pressroom/components";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { OfflineNote, useOnline } from "../sync";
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
import { Icon } from "../reader/icons";
import { LibrarySetup } from "./LibrarySetup";
import { RepositoryPicker } from "./RepositoryPicker";
import { SavedItemView } from "./SavedItemView";
import { LIBRARY_CHANGED, openQuickSave } from "./changed";
import { SkelRows, SkelSplit } from "../loading";
import { LibrarySync } from "./LibrarySync";
import { LibraryTabs, libraryTabScreen } from "./LibraryTabs";

export interface LibraryScreenProps {
  bridge: Bridge;
  accounts: Account[];
  /** Which items to list; the sidebar sets it. Undefined = all. */
  filter?: LibraryFilter;
  /** The item open; undefined = none. */
  itemId?: string;
  /** Open an item, or the list (undefined). */
  onOpen(itemId: string | undefined): void;
  onTab?(screen: import("../shell/nav").Screen): void;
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

/** Saved links: save one, browse them, open one. Account-wide, not per site. */
export function LibraryScreen({
  bridge,
  accounts,
  itemId,
  filter,
  onOpen,
  onTab,
}: LibraryScreenProps) {
  const online = useOnline();
  const [status, setStatus] = useState<LibraryStatus | null>(null);
  const [items, setItems] = useState<SavedItemSummary[] | null>(null);
  const [item, setItem] = useState<SavedItem | null>(null);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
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

  // A save from the Save-to-Library dialog (or anywhere else) shows up here without a reload.
  useEffect(() => {
    const again = () => {
      void bridge.getLibrary().then(
        (st) => {
          // Only a library that has just been started changes the status; keep the open item as is.
          setStatus((old) => (old?.set === st.set ? old : st));
          if (st.set) void reload();
        },
        () => {},
      );
    };
    window.addEventListener(LIBRARY_CHANGED, again);
    return () => window.removeEventListener(LIBRARY_CHANGED, again);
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

  return (
    <section aria-label="Library" className="lib">
      <PageHeader
        title="Library"
        info={<span className="pr-header-note">{items?.length ?? 0} saved</span>}
        actions={
          <>
            <LibrarySync bridge={bridge} />
            {items?.length !== 0 && (
              <span className="lib-hseg" role="group" aria-label="Order">
                <Button aria-pressed={newest} onPress={() => setNewest(true)}>
                  Newest
                </Button>
                <Button aria-pressed={!newest} onPress={() => setNewest(false)}>
                  Oldest
                </Button>
              </span>
            )}
          </>
        }
      />
      <div className="lib-section-nav">
        <LibraryTabs value="saved" onChange={(tab) => onTab?.(libraryTabScreen(tab))} />
      </div>
      {error && <Notice kind="error">{error}</Notice>}
      {!status.repoUrl && !attaching && (
        <p className="lib-sync" role="status">
          <span>
            Saved on this device only. Sync with a repository to have your library on every device.
          </span>
          <Button onPress={() => setAttaching(true)}>Sync with a repository…</Button>
        </p>
      )}
      {!status.repoUrl && attaching && (
        <Dialog
          open
          width={560}
          onOpenChange={(o) => !o && setAttaching(false)}
          title="Pick a repository"
          description={
            <>
              An empty repository is fine, or one without a <code>saved/</code> folder. Your saved
              items are added to it; nothing else in it changes.
            </>
          }
        >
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
        </Dialog>
      )}

      {items !== null && items.length === 0 ? (
        <section className="pr-start" aria-labelledby="pr-start-title">
          <h2 id="pr-start-title">Nothing saved yet</h2>
          <p>
            Keep articles, discussions and quotes you want to come back to. A saved link keeps a
            readable copy, your note and your highlights.
          </p>
          <button
            type="button"
            className="lib-fld lib-url lib-dummy"
            disabled={!online}
            onClick={openQuickSave}
            aria-label="Save a link to the Library"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1" />
              <path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />
            </svg>
            <span>Save a link…</span>
            <Kbd aria-hidden>⌘⇧L</Kbd>
          </button>
          <OfflineNote online={online} needs="Saving a link" />
          <Divider title="Other ways to save" />
          <div className="pr-start-row">
            <Icon name="rss" />
            <span className="pr-start-what">
              <strong>From the Reader</strong>
              <span>Open a post's menu and choose Save to Library.</span>
            </span>
          </div>
          <div className="pr-start-row">
            <Icon name="quote" />
            <span className="pr-start-what">
              <strong>Quote and link</strong>
              <span>
                Press <Kbd>⌘⇧K</Kbd> in any post to link or quote a saved item.
              </span>
            </span>
          </div>
        </section>
      ) : (
        <div className="lib-split">
          <div className="lib-panel lib-list">
            <div className="lib-save">
              <button
                type="button"
                className="lib-fld lib-url lib-dummy"
                disabled={!online}
                onClick={openQuickSave}
                aria-label="Save a link to the Library"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1" />
                  <path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />
                </svg>
                <span>Save a link…</span>
                <Kbd aria-hidden>⌘⇧L</Kbd>
              </button>
              <OfflineNote online={online} needs="Saving a link" />
            </div>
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
                <Kbd aria-hidden>⌘F</Kbd>
              </label>
              <span className="lib-lcount">
                {shown.length} {newest ? "newest first" : "oldest first"}
              </span>
            </div>
            {items === null ? (
              <SkelRows n={6} tile label="Loading saved items" />
            ) : items.length === 0 ? (
              <div className="lib-empty">
                <h2>Nothing saved yet</h2>
                <p>
                  Paste a link above when something catches your eye. Later, press <Kbd>⌘⇧K</Kbd> in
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
      )}
    </section>
  );
}
