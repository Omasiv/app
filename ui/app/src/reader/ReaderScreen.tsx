import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Dialog } from "@pressroom/components";
import { Preview } from "@pressroom/editor";
import {
  errorText,
  type Bridge,
  type FeedItem,
  type LibraryStatus,
  type FeedItemDetail,
  type Subscription,
  type Highlight,
} from "@pressroom/bridge";
import { useCommands } from "@pressroom/commands";
import { PageHeader } from "../shell/PageHeader";
import { whenText } from "../library/badges";
import { usePublishReaderSources } from "./sources";
import { AddFeed } from "./AddFeed";
import { ManageFeeds } from "./ManageFeeds";
import { Reactions } from "./Reactions";
import { FeedTile, KindIcon } from "./FeedTile";
import { Icon } from "./icons";
import { parseHN, type HNStory } from "./hn";
import { HNDiscussion } from "./HNDiscussion";
import { LIBRARY_CHANGED, libraryChanged } from "../library/changed";
import { OriginalPage } from "./OriginalPage";
import { QuoteSaver, type QuoteSaverHandle } from "./QuoteSaver";
import { QuotesDrawer } from "./QuotesDrawer";
import { ReadingMenu } from "./ReadingMenu";
import { MEASURE, minutesOf, useReadingPrefs } from "./readingPrefs";
import { SkelSplit } from "../loading";

export interface ReaderScreenProps {
  bridge: Bridge;
  /** Narrow to one subscription or one folder; neither = everything. */
  source?: string;
  folder?: string;
  /** The post open; undefined = none. */
  itemId?: string;
  /** Include posts already read. */
  all: boolean;
  /** Goes up when a background check brought new posts: the lists reload. */
  generation?: number;
  onOpen(itemId: string | undefined): void;
  onView(all: boolean): void;
  /** Opens the atproto accounts, for reacting without one signed in. */
  onOpenSettings?(): void;
  /** Opens Explore, the curated lists of feeds. */
  onExplore?(): void;
  /** Tells the shell reading mode went on or off (it folds the sidebar and dims the chrome). */
  onReadingChange?(on: boolean): void;
}

interface Note {
  kind: "ok" | "warn";
  text: string;
}

const plain = (s: string) =>
  s
    .replace(/<[^>]*>/g, "")
    .replace(/\s+/g, " ")
    .trim();
const host = (u: string) => {
  try {
    return new URL(u).host;
  } catch {
    return u;
  }
};

/** Posts from the feeds you follow: a list and the open post. Account-wide, not per site. */
export function ReaderScreen({
  bridge,
  source,
  folder,
  itemId,
  all,
  generation = 0,
  onOpen,
  onView,
  onOpenSettings,
  onExplore,
  onReadingChange,
}: ReaderScreenProps) {
  const [sources, setSources] = useState<Subscription[] | null>(null);
  const [items, setItems] = useState<FeedItem[] | null>(null);
  const [detail, setDetail] = useState<FeedItemDetail | null>(null);
  // The original web page shown in place of the article text, for the post it was opened on.
  const [webFor, setWebFor] = useState("");
  // Which page the web view shows: the post's own link, or one the post points to (an HN discussion).
  const [webSrc, setWebSrc] = useState("");
  const webKey = detail ? `${detail.sourceId}/${detail.id}` : "";
  const web = !!detail?.url && webKey !== "" && webFor === webKey;
  const hn = useMemo(
    () => (detail ? parseHN(detail.content || detail.summary || "") : null),
    [detail],
  );
  // Once the post's title scrolls out of view, a small title pill takes its place at the top.
  const titleRef = useRef<HTMLHeadingElement>(null);
  const [titleGone, setTitleGone] = useState(false);
  useEffect(() => {
    setTitleGone(false);
    const el = titleRef.current;
    if (!el || typeof IntersectionObserver === "undefined") return;
    const io = new IntersectionObserver(
      ([e]) =>
        setTitleGone(!e.isIntersecting && e.boundingClientRect.top < (e.rootBounds?.top ?? 0) + 60),
      { root: el.closest(".rd-ascroll"), rootMargin: "-60px 0px 0px 0px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, [webKey, web]);
  const [adding, setAdding] = useState(false);
  const [managing, setManaging] = useState(false);
  const [busy, setBusy] = useState(false);
  const [note, setNote] = useState<Note | null>(null);
  // Notes are toasts: a good one goes by itself; a warning waits to be dismissed.
  useEffect(() => {
    if (note?.kind !== "ok") return;
    const t = setTimeout(() => setNote(null), 4000);
    return () => clearTimeout(t);
  }, [note]);
  // What's already in the Library, so Save shows it.
  // Read again whenever the Library may have changed: a post opened, the window back in front, or
  // a save from the quick-save popover (⌘⇧L) while the Reader stays open. It's a local read.
  const [saved, setSaved] = useState<Set<string>>(new Set());
  const [savedIds, setSavedIds] = useState<Map<string, string>>(new Map());
  const [quotes, setQuotes] = useState<Highlight[]>([]);
  const [showQuotes, setShowQuotes] = useState(false);
  const quoteBox = useRef<QuoteSaverHandle>(null);
  const [prefs, setPrefs] = useReadingPrefs();
  const [search, setSearch] = useState("");
  const [markMenu, setMarkMenu] = useState(false);
  // Reading mode: the post takes the whole pane, and a pill at the bottom moves between posts.
  const [reading, setReading] = useState(false);
  useEffect(() => {
    onReadingChange?.(reading);
  }, [reading, onReadingChange]);
  // Leaving the Reader leaves reading mode.
  useEffect(() => () => onReadingChange?.(false), [onReadingChange]);
  const [libTick, setLibTick] = useState(0);
  useEffect(() => {
    const bump = () => document.visibilityState === "visible" && setLibTick((n) => n + 1);
    window.addEventListener("focus", bump);
    document.addEventListener("visibilitychange", bump);
    window.addEventListener(LIBRARY_CHANGED, bump);
    return () => {
      window.removeEventListener("focus", bump);
      document.removeEventListener("visibilitychange", bump);
      window.removeEventListener(LIBRARY_CHANGED, bump);
    };
  }, []);
  const openUrl = detail?.url;
  useEffect(() => {
    let live = true;
    bridge.listSaved().then(
      (xs) => {
        if (!live) return;
        setSaved(new Set(xs.flatMap((x) => [x.url, x.discussion].filter(Boolean))));
        setSavedIds(new Map(xs.filter((x) => x.highlights > 0).map((x) => [x.url, x.id])));
      },
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, libTick, openUrl]);
  const [error, setError] = useState("");
  const [repo, setRepo] = useState<LibraryStatus | null>(null);
  // Selecting posts for a bulk action; a pick is "<source>/<post>".
  const [selecting, setSelecting] = useState(false);
  const [picked, setPicked] = useState<Set<string>>(new Set());

  const loadSources = useCallback(
    () => bridge.listFeedSources().then(setSources, (e) => setError(errorText(e))),
    [bridge],
  );
  const loadItems = useCallback(
    () =>
      bridge
        .listFeedItems({ sourceId: source, folder, unreadOnly: !all })
        .then(setItems, (e) => setError(errorText(e))),
    [bridge, source, folder, all],
  );
  useEffect(() => void loadSources(), [loadSources, generation]);
  useEffect(() => void loadItems(), [loadItems, generation]);
  useEffect(
    () => void bridge.getReaderRepo().then(setRepo, () => {}),
    [bridge, generation, sources?.length],
  );
  usePublishReaderSources(sources, repo?.set ? repo : null);

  const current = sources?.find((s) => s.id === source);
  const title = current?.title ?? folder ?? (all ? "All items" : "Unread");
  const totalUnread = useMemo(() => (sources ?? []).reduce((n, s) => n + s.unread, 0), [sources]);

  // Open the first post when none is chosen, or the chosen one has left the list.
  // Close clears the post until another is picked (picking one changes itemId).
  const [closedOn, setClosedOn] = useState<string | null>(null);
  const closed = closedOn !== null && closedOn === (itemId ?? "");
  const open = closed
    ? undefined
    : (items?.find((i) => i.id === itemId) ?? (itemId ? undefined : items?.[0]));
  useEffect(() => {
    if (items && !itemId && items[0] && !closed) onOpen(items[0].id);
  }, [items, itemId, onOpen, closed]);
  // Reading mode is for a post: closing it, an empty list or Manage leaves the mode.
  const hasPost = !!open && !managing;
  useEffect(() => {
    if (!hasPost) setReading(false);
  }, [hasPost]);

  // Reading a post marks it read. The list keeps it (greyed), so it doesn't jump away under you.
  useEffect(() => {
    if (!open) {
      setDetail(null);
      return;
    }
    let live = true;
    bridge.getFeedItem(open.sourceId, open.id).then(
      async (d) => {
        if (!live) return;
        setDetail(d);
        if (!d.read && prefs.markRead === "open") {
          await bridge.markFeedItem(d.sourceId, d.id, true).catch(() => {});
          if (!live) return;
          setDetail({ ...d, read: true });
          setItems(
            (cur) =>
              cur?.map((x) =>
                x.id === d.id && x.sourceId === d.sourceId ? { ...x, read: true } : x,
              ) ?? cur,
          );
          void loadSources();
        }
      },
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, open?.id, open?.sourceId]); // eslint-disable-line react-hooks/exhaustive-deps

  const run = async (f: () => Promise<void>) => {
    setBusy(true);
    setError("");
    setNote(null);
    try {
      await f();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const refresh = (ids?: string[]) =>
    run(async () => {
      const res = await bridge.refreshFeeds(ids ?? (source ? [source] : undefined));
      const failed = res.filter((r) => r.error);
      const added = res.reduce((n, r) => n + r.added, 0);
      const posts = `${added} new post${added === 1 ? "" : "s"}.`;
      if (failed.length) {
        const names = failed
          .map(
            (r) => `${sources?.find((s) => s.id === r.sourceId)?.title ?? r.sourceId} (${r.error})`,
          )
          .join(" and ");
        setNote({
          kind: "warn",
          text: `${posts} ${failed.length} feed${failed.length === 1 ? " couldn't" : "s couldn't"} be fetched: ${names}.`,
        });
      } else setNote({ kind: "ok", text: added ? posts : "Up to date." });
      await Promise.all([loadSources(), loadItems()]);
    });
  const keyOf = (x: FeedItem) => `${x.sourceId}/${x.id}`;
  const clearPicks = () => setPicked(new Set());
  const stopSelecting = () => {
    setSelecting(false);
    clearPicks();
  };
  const togglePick = (x: FeedItem) =>
    setPicked((p) => {
      const n = new Set(p);
      if (!n.delete(keyOf(x))) n.add(keyOf(x));
      return n;
    });
  // An empty list has nothing to select.
  useEffect(() => {
    if (items && items.length === 0) stopSelecting();
  }, [items]); // eslint-disable-line react-hooks/exhaustive-deps
  // Picks of posts that left the list (read in Unread, a feed change) are dropped.
  useEffect(() => {
    if (!items) return;
    setPicked((p) => {
      const keep = new Set([...p].filter((k) => items.some((x) => keyOf(x) === k)));
      return keep.size === p.size ? p : keep;
    });
  }, [items]); // eslint-disable-line react-hooks/exhaustive-deps
  const allPicked = !!items && items.length > 0 && items.every((x) => picked.has(keyOf(x)));
  const bulk = (read: boolean) =>
    run(async () => {
      const chosen = (items ?? []).filter((x) => picked.has(keyOf(x)));
      await bridge.markFeedItems(
        chosen.map((x) => ({ sourceId: x.sourceId, itemId: x.id })),
        read,
      );
      setNote({
        kind: "ok",
        text: `Marked ${chosen.length} ${chosen.length === 1 ? "post" : "posts"} ${read ? "read" : "unread"}.`,
      });
      clearPicks();
      await Promise.all([loadSources(), loadItems()]);
    });
  const bulkSave = () =>
    run(async () => {
      const chosen = (items ?? []).filter((x) => picked.has(keyOf(x)) && x.url);
      for (const x of chosen) await bridge.saveItem({ url: x.url });
      setNote({
        kind: "ok",
        text: `Saved ${chosen.length} ${chosen.length === 1 ? "post" : "posts"} to the Library.`,
      });
      clearPicks();
    });
  const toggleRead = (d: FeedItemDetail) =>
    run(async () => {
      await bridge.markFeedItem(d.sourceId, d.id, !d.read);
      setDetail({ ...d, read: !d.read });
      setItems(
        (cur) =>
          cur?.map((x) =>
            x.id === d.id && x.sourceId === d.sourceId ? { ...x, read: !d.read } : x,
          ) ?? cur,
      );
      await loadSources();
    });
  const saveToLibrary = (d: FeedItemDetail) =>
    run(async () => {
      if (saved.has(d.url)) {
        setNote({ kind: "ok", text: "Already in your Library." });
        return;
      }
      const s = await bridge.saveItem({ url: d.url });
      setSaved((cur) => new Set(cur).add(d.url).add(s.url));
      libraryChanged();
      setNote({ kind: "ok", text: `Saved “${s.title}” to the Library.` });
    });
  // A selected passage goes to the Library as a highlight; the link is saved too if it wasn't.
  const saveQuote = (url: string, text: string, quoteNote?: string) =>
    run(async () => {
      const it = await bridge.saveItem({ url, quotes: [{ text, note: quoteNote }] });
      setSaved((cur) => new Set(cur).add(url));
      setSavedIds((cur) => new Map(cur).set(url, it.id));
      if (url === quoteUrl) setQuotes(it.highlightList);
      libraryChanged();
      setNote({
        kind: "ok",
        text: quoteNote ? "Quote and note saved." : "Quote saved to the Library.",
      });
    });
  const removeQuote = (h: Highlight) =>
    run(async () => {
      if (!quoteId) return;
      const it = await bridge.updateSaved(quoteId, { highlights: quotes.filter((x) => x !== h) });
      setQuotes(it.highlightList);
      libraryChanged();
      setNote({ kind: "ok", text: "Quote removed." });
    });
  // The quotes saved for the page being read, to mark in its text.
  const quoteUrl = detail ? (web ? webSrc || detail.url : detail.url) : "";
  const quoteId = savedIds.get(quoteUrl) ?? "";
  useEffect(() => {
    if (!quoteId) return setQuotes([]);
    let live = true;
    bridge.getSaved(quoteId).then(
      (it) => live && setQuotes(it.highlightList),
      () => live && setQuotes([]),
    );
    return () => {
      live = false;
    };
  }, [bridge, quoteId, libTick]);
  const reload = () => {
    void loadSources();
    void loadItems();
  };

  // A feed set to open as the full article opens each post's page (an HN post keeps its card).
  const readable = !!detail && !!sources?.find((x) => x.id === detail.sourceId)?.options.readable;
  useEffect(() => {
    if (readable && detail?.url && !hn) {
      setWebSrc("");
      setWebFor(webKey);
    }
  }, [readable, webKey]); // eslint-disable-line react-hooks/exhaustive-deps

  // Marking read at the end: when the end of the post comes into view.
  const endRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = endRef.current;
    if (prefs.markRead !== "end" || !el || !detail || detail.read) return;
    if (typeof IntersectionObserver === "undefined") return;
    const d = detail;
    const io = new IntersectionObserver(([e]) => {
      if (!e?.isIntersecting) return;
      io.disconnect();
      void bridge.markFeedItem(d.sourceId, d.id, true).then(
        () => {
          setDetail((cur) => (cur && cur.id === d.id ? { ...cur, read: true } : cur));
          setItems(
            (cur) =>
              cur?.map((x) =>
                x.id === d.id && x.sourceId === d.sourceId ? { ...x, read: true } : x,
              ) ?? cur,
          );
          void loadSources();
        },
        () => {},
      );
    });
    io.observe(el);
    return () => io.disconnect();
  }, [prefs.markRead, detail?.id, detail?.read, web]); // eslint-disable-line react-hooks/exhaustive-deps

  // Search narrows the loaded list: title, summary, feed and author.
  const q = search.trim().toLowerCase();
  const list = useMemo(
    () =>
      !items || !q
        ? items
        : items.filter((x) =>
            `${x.title}\n${x.summary}\n${x.sourceTitle}\n${x.author}`.toLowerCase().includes(q),
          ),
    [items, q],
  );

  // Mark older posts read, in what's shown (a feed, a folder or everything).
  const markOlder = (before: Date | null, what: string) =>
    run(async () => {
      setMarkMenu(false);
      if (before)
        await bridge.markFeedsReadBefore(source ?? "", folder ?? "", before.toISOString());
      else await bridge.markFeedsRead(source ?? "", folder ?? "");
      setNote({ kind: "ok", text: `Marked ${what} read.` });
      await Promise.all([loadSources(), loadItems()]);
    });

  // J and K move through the list, M toggles read, S saves to the Library. Typing in a field ignores them.
  const at =
    list && open ? list.findIndex((x) => x.id === open.id && x.sourceId === open.sourceId) : -1;
  const go = (n: number) => {
    const next = list?.[n];
    if (next) onOpen(next.id);
  };
  const nextUnread = list?.slice(at + 1).find((x) => !x.read);
  // Space pages through the post, and at its end goes on to the next unread one.
  const page = (dir: 1 | -1) => {
    const el = document.querySelector<HTMLElement>(".rd-art .rd-ascroll");
    if (!el) return;
    const atEnd = el.scrollTop + el.clientHeight >= el.scrollHeight - 4;
    if (dir === 1 && atEnd) {
      if (nextUnread) onOpen(nextUnread.id);
      return;
    }
    el.scrollBy({ top: dir * (el.clientHeight - 80), behavior: "smooth" });
  };
  useCommands([
    {
      id: "reader.reading-mode",
      title: reading ? "Leave reading mode" : "Reading mode",
      keys: "$mod+Shift+f",
      group: "Reader",
      enabled: !!detail || reading,
      run: () => setReading((v) => !v),
    },
    {
      id: "reader.reading-exit",
      title: "Leave reading mode",
      keys: "Escape",
      group: "Reader",
      enabled: reading && !selecting,
      run: () => setReading(false),
    },
    {
      id: "reader.clear-selection",
      title: "Clear selection",
      keys: "Escape",
      group: "Reader",
      enabled: selecting,
      run: () => (picked.size > 0 ? clearPicks() : stopSelecting()),
    },
    {
      id: "reader.next",
      title: "Next post",
      keys: "j",
      group: "Reader",
      enabled: !!list && at < list.length - 1,
      run: () => go(at + 1),
    },
    {
      id: "reader.previous",
      title: "Previous post",
      keys: "k",
      group: "Reader",
      enabled: at > 0,
      run: () => go(at - 1),
    },
    {
      id: "reader.toggle-read",
      title: "Mark post read or unread",
      keys: "m",
      group: "Reader",
      enabled: !!detail && !busy,
      run: () => {
        if (detail) void toggleRead(detail);
      },
    },
    {
      id: "reader.open-browser",
      title: "Open post in browser",
      keys: "o",
      group: "Reader",
      enabled: !!detail?.url,
      run: () => {
        if (detail) void bridge.openUrl((web && webSrc) || detail.url).catch(() => {});
      },
    },
    {
      id: "reader.page-down",
      title: "Page down, then next unread",
      keys: "Space",
      group: "Reader",
      enabled: !!detail,
      run: () => page(1),
    },
    {
      id: "reader.page-up",
      title: "Page up",
      keys: "Shift+Space",
      group: "Reader",
      enabled: !!detail,
      run: () => page(-1),
    },
    {
      id: "reader.mark-unread",
      title: "Mark post unread",
      keys: "u",
      group: "Reader",
      enabled: !!detail?.read && !busy,
      run: () => {
        if (detail) void toggleRead(detail);
      },
    },
    {
      id: "reader.quote",
      title: "Save the selected text as a quote",
      keys: "q",
      group: "Reader",
      enabled: !!detail,
      run: () => {
        if (!quoteBox.current?.saveSelection())
          setNote({ kind: "warn", text: "Select some text in the post first." });
      },
    },
    {
      id: "reader.search",
      title: "Search posts",
      keys: "/",
      group: "Reader",
      run: () => document.querySelector<HTMLInputElement>(".rd-search input")?.focus(),
    },
    {
      id: "reader.save",
      title: "Save post to Library",
      keys: "s",
      group: "Reader",
      enabled: !!detail?.url && !busy,
      run: () => {
        if (detail) void saveToLibrary(detail);
      },
    },
  ]);

  if (!sources)
    return error ? <p className="pr-status">{error}</p> : <SkelSplit label="Loading the Reader" />;
  const folders = [...new Set(sources.map((s) => s.folder).filter(Boolean))];

  const header = (
    <PageHeader
      title={managing ? "Feeds" : title}
      info={managing ? undefined : <span className="pr-header-note">{totalUnread}</span>}
      actions={
        <>
          {!managing && (
            <span className="rd-view-switch pr-seg" role="group" aria-label="Post filter">
              <button type="button" aria-pressed={!all} onClick={() => onView(false)}>
                Unread
              </button>
              <button type="button" aria-pressed={all} onClick={() => onView(true)}>
                All
              </button>
            </span>
          )}
          {!managing && sources.length > 0 && (
            <>
              <button
                type="button"
                disabled={busy}
                onClick={() => void refresh()}
                aria-label="Refresh"
              >
                <Icon name="refresh" />
              </button>
              <button
                type="button"
                aria-pressed={reading}
                aria-label={reading ? "Leave reading mode" : "Reading mode"}
                title={reading ? "Leave reading mode (⌘⇧F)" : "Reading mode (⌘⇧F)"}
                disabled={!detail && !reading}
                onClick={() => setReading((v) => !v)}
              >
                <Icon name={reading ? "shrink" : "expand"} />
              </button>
            </>
          )}
          <button type="button" onClick={() => setManaging((v) => !v)} aria-pressed={managing}>
            <Icon name="sliders" /> Manage
          </button>
          <button
            type="button"
            className="pr-primary"
            onClick={() => setAdding((v) => !v)}
            aria-expanded={adding}
          >
            <Icon name="plus" /> Add feed
          </button>
        </>
      }
    />
  );

  const banner = (
    <>
      <Dialog
        open={adding && sources.length > 0}
        width={520}
        title="Add a feed"
        onOpenChange={(o) => !o && setAdding(false)}
      >
        <AddFeed
          bridge={bridge}
          folders={folders}
          onCancel={() => setAdding(false)}
          onExplore={
            onExplore &&
            (() => {
              setAdding(false);
              onExplore();
            })
          }
          onAdded={(s) => {
            setAdding(false);
            setNote({ kind: "ok", text: `Following ${s.title}.` });
            reload();
          }}
        />
      </Dialog>
      {error && (
        <p role="alert" className="ctl-notice err rd-toast">
          <Icon name="warn" />
          <span className="grow">{error}</span>
        </p>
      )}
      {note && (
        <div
          role="status"
          className={`rd-note rd-toast ctl-notice ${note.kind === "ok" ? "info" : "warn"}`}
        >
          <Icon name={note.kind === "ok" ? "check" : "warn"} />
          <span className="grow">{note.text}</span>
          <button
            type="button"
            className="ctl-btn sm icon"
            aria-label="Dismiss"
            onClick={() => setNote(null)}
          >
            <Icon name="close" />
          </button>
        </div>
      )}
    </>
  );

  if (managing) {
    return (
      <section aria-label="Reader" className="rd">
        {header}
        {banner}
        <ManageFeeds
          bridge={bridge}
          sources={sources}
          onChanged={reload}
          onClose={() => setManaging(false)}
        />
      </section>
    );
  }

  if (sources.length === 0) {
    return (
      <section aria-label="Reader" className="rd">
        {header}
        {banner}
        <section className="ctl-panel rd-center">
          <div className="rd-emark">
            <Icon name="rss" />
          </div>
          <h2>Follow your first feed</h2>
          <p>
            Paste a site, a feed address, or a Bluesky handle. We find the feed for you. What you
            follow is saved to your reader repository.
          </p>
          <AddFeed bridge={bridge} folders={[]} first onAdded={reload} />
          <button type="button" className="ctl-btn sm" onClick={() => setManaging(true)}>
            Import OPML…
          </button>
        </section>
      </section>
    );
  }

  const sub = detail ? sources.find((s) => s.id === detail.sourceId) : undefined;
  const feedErr = sub?.error ? sub : undefined;
  const empty = items !== null && items.length === 0;

  return (
    <section aria-label="Reader" className="rd">
      {header}
      {banner}
      {empty ? (
        <section className="ctl-panel rd-center">
          <div className="rd-emark">
            <Icon name={all ? "mail" : "check"} />
          </div>
          <h2>{all ? "No posts yet" : "All caught up"}</h2>
          <p>
            {all
              ? `You follow ${sources.length} feed${sources.length === 1 ? "" : "s"}, but they have not published anything we can show. New posts appear here when they arrive.`
              : `Nothing unread across ${sources.length} feed${sources.length === 1 ? "" : "s"}.`}
          </p>
          {all ? (
            <button
              type="button"
              className="ctl-btn"
              disabled={busy}
              onClick={() => void refresh()}
            >
              Refresh
            </button>
          ) : (
            <button type="button" className="ctl-btn" onClick={() => onView(true)}>
              Show all items
            </button>
          )}
        </section>
      ) : (
        <div className={`rd-panes${reading ? " rd-reading" : ""}`}>
          <section className="ctl-panel rd-plist" aria-label="Posts" hidden={reading}>
            <div className="rd-lh">
              <label className="rd-search">
                <Icon name="search" />
                <span className="lib-vh">Search posts</span>
                <input
                  type="search"
                  value={search}
                  placeholder={`Search ${list ? list.length : ""} ${all ? "posts" : "unread"}`}
                  onChange={(e) => setSearch(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Escape") {
                      e.stopPropagation();
                      setSearch("");
                      e.currentTarget.blur();
                    }
                  }}
                />
              </label>
              <span
                className="rd-markmenu"
                onBlur={(e) => {
                  if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setMarkMenu(false);
                }}
              >
                <button
                  type="button"
                  className="ctl-btn sm"
                  aria-expanded={markMenu}
                  aria-haspopup="menu"
                  disabled={busy}
                  onClick={() => setMarkMenu((m) => !m)}
                >
                  <Icon name="check" /> Mark read
                </button>
                {markMenu && (
                  <span className="rd-menu" role="menu" aria-label="Mark read">
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() =>
                        void markOlder(new Date(Date.now() - 86_400_000), "posts older than a day")
                      }
                    >
                      Older than a day
                    </button>
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() =>
                        void markOlder(
                          new Date(Date.now() - 7 * 86_400_000),
                          "posts older than a week",
                        )
                      }
                    >
                      Older than a week
                    </button>
                    {open?.published && (
                      <button
                        type="button"
                        role="menuitem"
                        onClick={() =>
                          void markOlder(new Date(open.published), "posts older than this one")
                        }
                      >
                        Older than this post
                      </button>
                    )}
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() => void markOlder(null, "everything here")}
                    >
                      Everything here
                    </button>
                  </span>
                )}
              </span>
              <button
                type="button"
                className="ctl-btn sm"
                aria-pressed={selecting}
                onClick={() => (selecting ? stopSelecting() : setSelecting(true))}
              >
                {selecting ? "Done" : "Select"}
              </button>
            </div>
            {list === null ? (
              <ul className="rd-posts" aria-busy="true" aria-label="Loading posts">
                {[1, 2, 3, 4, 5, 6].map((k) => (
                  <li key={k} className="rd-post">
                    <span className="rd-ud r" />
                    <span className="rd-pb">
                      <span className="ctl-skel" />
                      <span className="ctl-skel" />
                      <span className="ctl-skel" />
                    </span>
                  </li>
                ))}
              </ul>
            ) : (
              <ul aria-label="Posts" className="rd-posts">
                {q && list.length === 0 && (
                  <li className="rd-noresult">No posts match “{search.trim()}”.</li>
                )}
                {list.map((x) => {
                  const on = !!open && x.id === open.id && x.sourceId === open.sourceId;
                  return (
                    <li key={keyOf(x)}>
                      <button
                        type="button"
                        className={`rd-post${x.read ? " read" : ""}${on && !selecting ? " on" : ""}${selecting && picked.has(keyOf(x)) ? " sel" : ""}`}
                        role={selecting ? "checkbox" : undefined}
                        aria-checked={selecting ? picked.has(keyOf(x)) : undefined}
                        aria-label={selecting ? `Select ${x.title}` : undefined}
                        onClick={() => (selecting ? togglePick(x) : onOpen(x.id))}
                        aria-current={on && !selecting ? "true" : undefined}
                      >
                        {selecting ? (
                          <span className="rd-cb" aria-hidden="true">
                            {picked.has(keyOf(x)) && <Icon name="check" />}
                          </span>
                        ) : (
                          <span
                            className={`rd-ud${x.read ? " r" : ""}`}
                            role={x.read ? undefined : "img"}
                            aria-label={x.read ? undefined : "Unread"}
                          />
                        )}
                        <span className="rd-pb">
                          <span className="rd-t">{x.title}</span>
                          {plain(x.summary) && <span className="rd-ex">{plain(x.summary)}</span>}
                          <span className="rd-meta">
                            <FeedTile title={x.sourceTitle} />
                            <span>
                              {x.sourceTitle}
                              {x.published ? ` · ${whenText(x.published)}` : ""}
                              {minutesOf(x.words) ? ` · ${minutesOf(x.words)} min` : ""}
                              {x.points ? ` · ${x.points} points` : ""}
                            </span>
                          </span>
                        </span>
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
          <article
            className={`ctl-panel rd-art${showQuotes ? " quotes" : ""}`}
            aria-label="Article"
            style={
              {
                "--rd-size": `${prefs.size}px`,
                "--rd-measure": MEASURE[prefs.width],
                "--rd-font": prefs.font === "sans" ? "var(--font-ui, system-ui, sans-serif)" : "",
              } as React.CSSProperties
            }
          >
            {detail ? (
              <>
                <QuoteSaver
                  ref={quoteBox}
                  quotes={quotes.map((h) => h.text)}
                  onSave={(t, n) => saveQuote(web ? webSrc || detail.url : detail.url, t, n)}
                >
                  {web ? (
                    <OriginalPage
                      key={webSrc || detail.url}
                      bridge={bridge}
                      url={webSrc || detail.url}
                      onLink={(u) => void bridge.openUrl(u).catch(() => {})}
                    />
                  ) : (
                    <div className="rd-ascroll">
                      {feedErr && (
                        <div className="ctl-notice warn" role="status">
                          <Icon name="warn" />
                          <div className="grow">
                            <b>{feedErr.title} couldn't be fetched.</b>{" "}
                            {feedErr.errorStatus
                              ? `The server answered HTTP ${feedErr.errorStatus}. `
                              : `${feedErr.error}. `}
                            Older posts are still here; we'll try again on the next refresh.
                          </div>
                          <button
                            type="button"
                            className="ctl-btn sm"
                            disabled={busy}
                            onClick={() => void refresh([feedErr.id])}
                          >
                            Try now
                          </button>
                          <button
                            type="button"
                            className="ctl-btn sm ghost"
                            onClick={() => setManaging(true)}
                          >
                            Edit feed
                          </button>
                        </div>
                      )}
                      <header className="rd-ahead">
                        <h1 ref={titleRef}>{detail.title}</h1>
                      </header>
                      <div className="rd-body">
                        {hn ? (
                          <>
                            <HNCard
                              story={hn}
                              onArticle={(u) => {
                                setWebSrc(u);
                                setWebFor(webKey);
                              }}
                            />
                            {hnID(hn.comments) > 0 && (
                              <HNDiscussion
                                key={hn.comments}
                                bridge={bridge}
                                id={hnID(hn.comments)}
                                onLink={(u) => void bridge.openUrl(u).catch(() => {})}
                              />
                            )}
                          </>
                        ) : (
                          <Preview
                            source={detail.content || detail.summary}
                            onLink={(u) => void bridge.openUrl(u).catch(() => {})}
                          />
                        )}
                        {!detail.content && detail.url && (
                          <>
                            <p>
                              This feed sends a summary, not the full post. Open the original to
                              read the rest.
                            </p>
                            <button
                              type="button"
                              className="ctl-btn"
                              onClick={() => void bridge.openUrl(detail.url).catch(() => {})}
                            >
                              Read on {host(detail.url)} <Icon name="open" />
                            </button>
                          </>
                        )}
                      </div>
                      <div ref={endRef} className="rd-end">
                        {nextUnread ? (
                          <button
                            type="button"
                            className="rd-next"
                            onClick={() => onOpen(nextUnread.id)}
                          >
                            <span>Next unread</span>
                            <b>{nextUnread.title}</b>
                            <kbd>Space</kbd>
                          </button>
                        ) : (
                          <span className="ctl-muted">That's everything unread here.</span>
                        )}
                      </div>
                    </div>
                  )}
                </QuoteSaver>
                {showQuotes && (
                  <QuotesDrawer
                    quotes={quotes}
                    onReveal={(t) => quoteBox.current?.reveal(t) ?? false}
                    onRemove={removeQuote}
                    onClose={() => setShowQuotes(false)}
                  />
                )}
                {sub && sub.kind !== "feed" && (
                  <Reactions
                    key={`${detail.sourceId}/${detail.id}`}
                    bridge={bridge}
                    sourceId={detail.sourceId}
                    itemId={detail.id}
                    onOpenSettings={onOpenSettings}
                  />
                )}
                <div className={`rd-topbar${titleGone || web ? " stuck" : ""}`}>
                  <div className="rd-src" aria-label="Post source" title={detail.sourceTitle}>
                    <FeedTile title={detail.sourceTitle} />
                    <b>{detail.sourceTitle}</b>
                    {sub && <KindIcon kind={sub.kind} />}
                    {detail.author && (
                      <>
                        <span aria-hidden="true">·</span>
                        <span>{detail.author}</span>
                      </>
                    )}
                    {detail.published && (
                      <>
                        <span aria-hidden="true">·</span>
                        <time dateTime={detail.published}>{whenText(detail.published)}</time>
                      </>
                    )}
                    {minutesOf(detail.words) > 0 && (
                      <>
                        <span aria-hidden="true">·</span>
                        <span>{minutesOf(detail.words)} min read</span>
                      </>
                    )}
                    {!detail.content && <span className="rd-badge">Summary only</span>}
                  </div>
                  <div className="rd-toptitle" aria-hidden={!(titleGone || web) || undefined}>
                    {detail.title}
                  </div>
                  <div className="rd-abar" role="toolbar" aria-label="Post actions">
                    <ReadingMenu prefs={prefs} onChange={setPrefs} />
                    {quotes.length > 0 && (
                      <button
                        type="button"
                        className={`rd-fab rd-qbtn${showQuotes ? " on" : ""}`}
                        aria-pressed={showQuotes}
                        aria-label={`Your quotes (${quotes.length})`}
                        title="Your quotes"
                        onClick={() => setShowQuotes((v) => !v)}
                      >
                        <Icon name="quote" />
                        <span className="rd-qn">{quotes.length}</span>
                      </button>
                    )}
                    {web && (
                      <button
                        type="button"
                        className="rd-fab"
                        aria-label="Show the post's text"
                        title="Back to the post"
                        onClick={() => {
                          setWebSrc("");
                          setWebFor("");
                        }}
                      >
                        <Icon name="text" />
                      </button>
                    )}
                    {detail.url && (
                      <button
                        type="button"
                        className="rd-fab"
                        aria-label="Open in browser"
                        title="Open in your browser"
                        onClick={() =>
                          void bridge.openUrl((web && webSrc) || detail.url).catch(() => {})
                        }
                      >
                        <Icon name="open" />
                      </button>
                    )}
                    {detail.url && (
                      <button
                        type="button"
                        className={`rd-fab${saved.has(detail.url) ? " rd-saved" : ""}`}
                        aria-pressed={saved.has(detail.url)}
                        aria-label={saved.has(detail.url) ? "In your Library" : "Save to Library"}
                        title={saved.has(detail.url) ? "In your Library" : "Save to Library (S)"}
                        disabled={busy}
                        onClick={() => void saveToLibrary(detail)}
                      >
                        <Icon name="star" />
                      </button>
                    )}
                    <button
                      type="button"
                      className={`rd-fab${detail.read ? " on" : ""}`}
                      aria-pressed={detail.read}
                      aria-label={detail.read ? "Mark unread" : "Mark read"}
                      title={detail.read ? "Mark unread (M)" : "Mark read (M)"}
                      disabled={busy}
                      onClick={() => void toggleRead(detail)}
                    >
                      <Icon name="check" />
                    </button>
                    <button
                      type="button"
                      className="rd-fab"
                      aria-label="Close post"
                      title="Close"
                      onClick={() => setClosedOn(itemId ?? "")}
                    >
                      <Icon name="close" />
                    </button>
                  </div>
                </div>
              </>
            ) : (
              items !== null && (
                <div className="rd-center rd-empty">
                  <span className="rd-empty-ic" aria-hidden="true">
                    <Icon name="text" />
                  </span>
                  <h2>{items.length ? "Choose a post" : "Nothing here yet"}</h2>
                  <p>
                    {items.length ? (
                      <>
                        Pick one from the list, or press <kbd>J</kbd> to start from the top.
                      </>
                    ) : (
                      "New posts from the feeds you follow show up here."
                    )}
                  </p>
                </div>
              )
            )}
          </article>
        </div>
      )}
      {reading && detail && list && (
        <div role="toolbar" aria-label="Reading" className="rd-readbar">
          <button
            type="button"
            aria-label="Previous post"
            title="Previous post (K)"
            disabled={at <= 0}
            onClick={() => go(at - 1)}
          >
            <Icon name="prev" />
          </button>
          <span className="rd-readpos" aria-live="polite">
            {at + 1} / {list.length}
          </span>
          <button
            type="button"
            aria-label="Next post"
            title="Next post (J)"
            disabled={at < 0 || at >= list.length - 1}
            onClick={() => go(at + 1)}
          >
            <Icon name="next" />
          </button>
          <span className="rd-readsep" aria-hidden="true" />
          <button
            type="button"
            disabled={!nextUnread}
            onClick={() => nextUnread && onOpen(nextUnread.id)}
          >
            Next unread
          </button>
          <button
            type="button"
            aria-pressed={detail.read}
            disabled={busy}
            onClick={() => void toggleRead(detail)}
          >
            <Icon name="check" /> {detail.read ? "Read" : "Mark read"}
          </button>
          <span className="rd-readsep" aria-hidden="true" />
          <button
            type="button"
            aria-label="Leave reading mode"
            title="Leave reading mode (esc)"
            onClick={() => setReading(false)}
          >
            <Icon name="shrink" />
          </button>
        </div>
      )}
      {selecting && picked.size > 0 && (
        <div role="toolbar" aria-label="Selection" className="pr-selection">
          <strong>{picked.size} selected</strong>
          <button
            type="button"
            disabled={busy}
            onClick={() => setPicked(allPicked ? new Set() : new Set((items ?? []).map(keyOf)))}
          >
            {allPicked ? "Select none" : "Select all"}
          </button>
          <button
            type="button"
            disabled={busy}
            className="pr-primary"
            onClick={() => void bulk(true)}
          >
            Mark read
          </button>
          <button type="button" disabled={busy} onClick={() => void bulk(false)}>
            Mark unread
          </button>
          <button type="button" disabled={busy} onClick={() => void bulkSave()}>
            Save to Library
          </button>
          <button type="button" aria-label="Clear selection" onClick={clearPicks}>
            Clear <kbd>esc</kbd>
          </button>
        </div>
      )}
    </section>
  );
}

const hnID = (u: string) => Number(u.match(/[?&]id=(\d+)/)?.[1] ?? 0);

/** A Hacker News story: where it links, its points and comments, and the article to open. */
function HNCard({ story, onArticle }: { story: HNStory; onArticle(url: string): void }) {
  const self = story.article === story.comments;
  return (
    <div className="rd-hn">
      {!self && <span className="rd-hn-host">{host(story.article)}</span>}
      <div className="rd-hn-stats">
        {story.points !== undefined && (
          <span>
            <b>{story.points}</b> {story.points === 1 ? "point" : "points"}
          </span>
        )}
        {story.count !== undefined && (
          <span>
            <b>{story.count}</b> {story.count === 1 ? "comment" : "comments"}
          </span>
        )}
      </div>
      {!self && (
        <div className="rd-hn-go">
          <button type="button" className="ctl-cta" onClick={() => onArticle(story.article)}>
            <Icon name="globe" /> Read the article
          </button>
        </div>
      )}
    </div>
  );
}
