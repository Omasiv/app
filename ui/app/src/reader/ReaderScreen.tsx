import {
  Button,
  Dialog,
  Fab,
  IconButton,
  Kbd,
  Menu,
  Notice,
  RowButton,
  Lightbox,
  ContextMenu,
  type ContextMenuItem,
  Divider,
  Cover,
  Progress,
  toast,
  Segmented,
  ActionBar,
} from "@pressroom/components";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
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
import { EpisodeHeader, VideoAttachment, runtime } from "./AudioPlayer";
import { READER_CHANGED, READER_REQUEST, takeReaderRequest } from "./feedActions";
import { enqueue } from "./audioSession";
import { LinkCard } from "./LinkCard";
import { FEED_READ, playTrack, seek, useAudioSession, type Track } from "./audioSession";
import { loadSpot } from "./audioMemory";
import { linkChapters, seekOf, upgradeImages } from "./episode";
import { VideoEmbed, withoutVideoChrome, youtubeId } from "./VideoEmbed";
import { QuoteSaver, type QuoteSaverHandle } from "./QuoteSaver";
import { QuotesDrawer } from "./QuotesDrawer";
import { ReadingMenu } from "./ReadingMenu";
import { MEASURE, minutesOf, useReadingPrefs } from "./readingPrefs";
import { SkelSplit, Skeleton } from "../loading";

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
/** A line of the post's summary; a Hacker News "Article URL: …" stub says nothing, so it is left out. */
const excerpt = (s: string) => {
  const t = plain(s);
  return /^(Article URL|Comments URL|Points|# Comments)/i.test(t) ? "" : t;
};
const host = (u: string) => {
  try {
    return new URL(u).host;
  } catch {
    return u;
  }
};

/** The share of an episode listened to (0 to 1), from the playing one or the saved position. */
function listened(x: FeedItem, audio: { track: Track | null; at: number; length: number }) {
  const e = x.enclosure;
  if (!e) return 0;
  const length = audio.track?.url === e.url && audio.length > 0 ? audio.length : e.seconds;
  const at = audio.track?.url === e.url ? audio.at : loadSpot(e.url);
  return length > 0 ? Math.min(1, at / length) : 0;
}

/** What a post is called in a list: its title, or for a short post with none, who wrote it. */
const headline = (x: { title: string; author: string; sourceTitle: string }) =>
  x.title || x.author || x.sourceTitle;

/** The small picture in a list row: a podcast's cover, or the first picture of a post. */
const thumbOf = (x: FeedItem) =>
  x.enclosure ? (isVideoFile(x.enclosure) ? "" : x.enclosure.image) : x.image;

/** A post that is a picture with a few words (a comic, a photo): shown wider, with the site link. */
const isPicturePost = (d: FeedItemDetail) => !!d.image && !d.enclosure && d.words < 150;

const hostOf = (url: string) => {
  try {
    return new URL(url).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
};

/** "Mon 24 Nov", with the year when it is not this one. */
const fullDate = (iso: string) => {
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return "";
  const year = t.getFullYear() === new Date().getFullYear() ? {} : { year: "numeric" as const };
  return t.toLocaleDateString(undefined, {
    weekday: "short",
    day: "numeric",
    month: "short",
    ...year,
  });
};

const isVideoFile = (e: { type: string }) => e.type.startsWith("video/");

/** What the player needs to know about a post's file, here and when the post is not open. */
const trackOf = (d: FeedItem): Track => ({
  url: d.enclosure!.url,
  title: headline(d),
  image: d.enclosure!.image,
  seconds: d.enclosure!.seconds,
  sourceId: d.sourceId,
  itemId: d.id,
  from: d.sourceTitle,
});

/** The post's text as the Reader shows it: video chrome out, chapter stamps linked, https pictures. */
function noteSource(d: FeedItemDetail, video: boolean): string {
  const md = d.content || d.summary;
  const body = video ? withoutVideoChrome(md) : md;
  return upgradeImages(d.enclosure && !isVideoFile(d.enclosure) ? linkChapters(body) : body);
}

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
  const audio = useAudioSession();
  const [zoom, setZoom] = useState({ src: "", alt: "", caption: "" });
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
  const [adding, setAdding] = useState(false);
  const [managing, setManaging] = useState(false);
  const [busy, setBusy] = useState(false);
  // Notes are toasts (the app's one toast stack).
  const setNote = (n: Note | null) => {
    if (n) toast({ title: n.text, kind: n.kind === "ok" ? "success" : "warn" });
  };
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
  // An episode listened to is marked read by the app (in Frame); this screen follows.
  useEffect(() => {
    const on = (e: Event) => {
      const t = (e as CustomEvent<Track>).detail;
      const same = (x: { id: string; sourceId: string }) =>
        x.id === t.itemId && x.sourceId === t.sourceId;
      setItems((cur) => cur?.map((x) => (same(x) ? { ...x, read: true } : x)) ?? cur);
      setDetail((cur) => (cur && same(cur) ? { ...cur, read: true } : cur));
      void loadSources();
    };
    window.addEventListener(FEED_READ, on);
    return () => window.removeEventListener(FEED_READ, on);
  }, [loadSources]);
  // A menu elsewhere asked for Add feed or Manage feeds (also before this screen was open).
  useEffect(() => {
    const take = () => {
      const what = takeReaderRequest();
      if (what === "add") setAdding(true);
      if (what === "manage") setManaging(true);
    };
    take();
    window.addEventListener(READER_REQUEST, take);
    return () => window.removeEventListener(READER_REQUEST, take);
  }, []);
  // The sidebar's feed menu (and an unfollow from it) changed things: reload.
  useEffect(() => {
    const on = () => {
      void loadSources();
      void loadItems();
    };
    window.addEventListener(READER_CHANGED, on);
    return () => window.removeEventListener(READER_CHANGED, on);
  }, [loadSources, loadItems]);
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
        if (!d.read && prefs.markRead === "open" && !d.enclosure) {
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
  // The right-click list for a post in the list: the same actions as the toolbar, without opening it.
  const rowMenu = (x: FeedItem): ContextMenuItem[] => {
    const mark = (read: boolean) =>
      run(async () => {
        await bridge.markFeedItem(x.sourceId, x.id, read);
        const same = (y: { id: string; sourceId: string }) =>
          y.id === x.id && y.sourceId === x.sourceId;
        setItems((cur) => cur?.map((y) => (same(y) ? { ...y, read } : y)) ?? cur);
        setDetail((cur) => (cur && same(cur) ? { ...cur, read } : cur));
        await loadSources();
      });
    return [
      { label: x.read ? "Mark as unread" : "Mark as read", onSelect: () => void mark(!x.read) },
      ...(x.enclosure && !isVideoFile(x.enclosure)
        ? [
            {
              label: "Add to queue",
              onSelect: () => {
                enqueue(trackOf(x));
                toast({ title: "Added to the queue.", kind: "success" });
              },
            },
          ]
        : []),
      {
        label: "Save to Library",
        disabled: !x.url || saved.has(x.url),
        title: saved.has(x.url) ? "Already in your Library" : undefined,
        onSelect: () =>
          void run(async () => {
            const s = await bridge.saveItem({ url: x.url });
            setSaved((cur) => new Set(cur).add(x.url).add(s.url));
            libraryChanged();
            setNote({ kind: "ok", text: `Saved “${s.title}” to the Library.` });
          }),
      },
      {
        label: "Open in browser",
        separatorBefore: true,
        disabled: !x.url,
        onSelect: () => void bridge.openUrl(x.url).catch(() => {}),
      },
      {
        label: "Copy link",
        disabled: !x.url,
        onSelect: () => {
          void navigator.clipboard.writeText(x.url);
          toast({ title: "Link copied.", kind: "success" });
        },
      },
    ];
  };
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
    if (prefs.markRead !== "end" || !el || !detail || detail.read || detail.enclosure) return;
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

  // Once the Reader is up, a failed action is a toast; before that the page shows the error.
  const loaded = !!sources;
  useEffect(() => {
    if (error && loaded) toast({ title: error, kind: "error" });
  }, [error, loaded]);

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
            <span className="rd-view-switch">
              <Segmented
                compact
                label="Post filter"
                value={all ? "all" : "unread"}
                onChange={(v) => onView(v === "all")}
                options={[
                  { value: "unread", label: "Unread" },
                  { value: "all", label: "All" },
                ]}
              />
            </span>
          )}
          {!managing && sources.length > 0 && (
            <>
              <IconButton label="Refresh" disabled={busy} onPress={() => void refresh()}>
                <Icon name="refresh" />
              </IconButton>
              <IconButton
                label={reading ? "Leave reading mode" : "Reading mode"}
                title={reading ? "Leave reading mode (⌘⇧F)" : "Reading mode (⌘⇧F)"}
                disabled={!detail && !reading}
                pressed={reading}
                onPress={() => setReading((v) => !v)}
              >
                <Icon name={reading ? "shrink" : "expand"} />
              </IconButton>
            </>
          )}
          <IconButton
            label="Manage feeds"
            pressed={managing}
            onPress={() => setManaging((v) => !v)}
          >
            <Icon name="sliders" />
          </IconButton>
          <span className="rd-add-btn">
            <Button
              variant="primary"
              size="small"
              icon={<Icon name="plus" />}
              aria-label="Add a feed"
              title="Add a feed"
              aria-expanded={adding}
              onPress={() => setAdding((v) => !v)}
            />
          </span>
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
          onAdd={() => setAdding(true)}
        />
      </section>
    );
  }

  if (sources.length === 0) {
    return (
      <section aria-label="Reader" className="rd">
        {header}
        {banner}
        <section className="pr-start" aria-labelledby="pr-start-title">
          <h2 id="pr-start-title">Follow your first feed</h2>
          <p>
            Paste a site, a feed address, or a Bluesky handle. We find the feed for you. What you
            follow is saved to your reader repository.
          </p>
          <AddFeed bridge={bridge} folders={[]} first onAdded={reload} />
          <Divider title="Or start from" />
          {onExplore && (
            <RowButton columns="20px minmax(0, 1fr)" onPress={onExplore}>
              <Icon name="globe" />
              <span className="pr-start-what">
                <strong>Browse Explore</strong>
                <span>Hand-picked blogs, newsletters, podcasts and channels.</span>
              </span>
            </RowButton>
          )}
          <RowButton columns="20px minmax(0, 1fr)" onPress={() => setManaging(true)}>
            <Icon name="folder" />
            <span className="pr-start-what">
              <strong>Import OPML</strong>
              <span>Bring your subscriptions over from another reader.</span>
            </span>
          </RowButton>
        </section>
      </section>
    );
  }

  const videoId = detail ? youtubeId(detail.url) : "";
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
            <Button disabled={busy} onPress={() => void refresh()}>
              Refresh
            </Button>
          ) : (
            <Button variant="primary" onPress={() => onView(true)}>
              Show all posts
            </Button>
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
              <Menu
                label="Mark read…"
                icon={<Icon name="check" />}
                disabled={busy}
                items={[
                  {
                    label: "Older than a day",
                    onSelect: () =>
                      void markOlder(new Date(Date.now() - 86_400_000), "posts older than a day"),
                  },
                  {
                    label: "Older than a week",
                    onSelect: () =>
                      void markOlder(
                        new Date(Date.now() - 7 * 86_400_000),
                        "posts older than a week",
                      ),
                  },
                  ...(open?.published
                    ? [
                        {
                          label: "Older than this post",
                          onSelect: () =>
                            void markOlder(new Date(open.published), "posts older than this one"),
                        },
                      ]
                    : []),
                  {
                    label: "Everything here",
                    onSelect: () => void markOlder(null, "everything here"),
                  },
                ]}
              />
              <IconButton
                label={selecting ? "Done selecting" : "Select posts"}
                pressed={selecting}
                onPress={() => (selecting ? stopSelecting() : setSelecting(true))}
              >
                <Icon name="list" />
              </IconButton>
            </div>
            {list === null ? (
              <ul className="rd-posts" aria-busy="true" aria-label="Loading posts">
                {[1, 2, 3, 4, 5, 6].map((k) => (
                  <li key={k} className="rd-post">
                    <span className="rd-ud r" />
                    <span className="rd-pb">
                      <Skeleton />
                      <Skeleton />
                      <Skeleton />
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
                      <ContextMenu label={`${headline(x)} actions`} items={rowMenu(x)}>
                        <RowButton
                          align="top"
                          selected={on}
                          checked={selecting ? picked.has(keyOf(x)) : undefined}
                          aria-label={selecting ? `Select ${headline(x)}` : undefined}
                          data-read={x.read ? "" : undefined}
                          onPress={() => (selecting ? togglePick(x) : onOpen(x.id))}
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
                          {thumbOf(x) && (
                            <span className="rd-cov">
                              <Cover src={thumbOf(x)} size={44} />
                            </span>
                          )}
                          <span className="rd-pb">
                            <span className="rd-t">{headline(x)}</span>
                            {excerpt(x.summary) && (
                              <span className="rd-ex">{excerpt(x.summary)}</span>
                            )}
                            <span className="rd-meta">
                              <span>
                                {x.sourceTitle}
                                {x.published ? ` · ${whenText(x.published)}` : ""}
                                {x.comments && !x.enclosure && hostOf(x.url)
                                  ? ` · ${hostOf(x.url)}`
                                  : x.enclosure?.seconds
                                    ? ` · ${runtime(x.enclosure.seconds)} listen`
                                    : minutesOf(x.words)
                                      ? ` · ${minutesOf(x.words)} min`
                                      : ""}
                              </span>
                            </span>
                            {x.enclosure && listened(x, audio) > 0 && (
                              <span className="rd-prog">
                                <Progress value={listened(x, audio)} label="Listened" />
                              </span>
                            )}
                          </span>
                        </RowButton>
                      </ContextMenu>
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
                "--rd-measure":
                  detail && isPicturePost(detail) ? "min(92%, 920px)" : MEASURE[prefs.width],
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
                        <Notice
                          kind="warn"
                          title={`${feedErr.title} couldn't be fetched.`}
                          actions={
                            <>
                              <Button
                                size="small"
                                disabled={busy}
                                onPress={() => void refresh([feedErr.id])}
                              >
                                Try now
                              </Button>
                              <Button
                                size="small"
                                variant="ghost"
                                onPress={() => setManaging(true)}
                              >
                                Edit feed
                              </Button>
                            </>
                          }
                        >
                          {(feedErr.errorStatus
                            ? `The server answered HTTP ${feedErr.errorStatus}. `
                            : `${feedErr.error}. `) +
                            "Older posts are still here; we'll try again on the next refresh."}
                        </Notice>
                      )}
                      {detail.enclosure && !isVideoFile(detail.enclosure) ? (
                        <EpisodeHeader
                          key={detail.id}
                          enclosure={detail.enclosure}
                          track={trackOf(detail)}
                          meta={[
                            detail.published ? fullDate(detail.published) : "",
                            detail.enclosure.seconds ? runtime(detail.enclosure.seconds) : "",
                          ]
                            .filter(Boolean)
                            .join(" · ")}
                          onOpen={() => void bridge.openUrl(detail.enclosure!.url).catch(() => {})}
                        />
                      ) : (
                        <header className="rd-ahead">
                          {detail.title ? (
                            <h1>{detail.title}</h1>
                          ) : (
                            <h1 className="rd-short">{headline(detail)}</h1>
                          )}
                        </header>
                      )}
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
                          <>
                            {detail.comments && (
                              <LinkCard
                                url={detail.url}
                                comments={detail.comments}
                                tags={detail.tags}
                                votes={detail.votes}
                                replies={detail.replies}
                                onArticle={() => {
                                  setWebSrc("");
                                  setWebFor(webKey);
                                }}
                                onDiscussion={() =>
                                  void bridge.openUrl(detail.comments).catch(() => {})
                                }
                              />
                            )}
                            {detail.enclosure && isVideoFile(detail.enclosure) && (
                              <VideoAttachment
                                key={detail.id}
                                enclosure={detail.enclosure}
                                title={detail.title}
                              />
                            )}
                            {videoId && (
                              <VideoEmbed
                                id={videoId}
                                title={detail.title}
                                onOpen={() => void bridge.openUrl(detail.url).catch(() => {})}
                              />
                            )}
                            {detail.enclosure && !isVideoFile(detail.enclosure) && (
                              <Divider title="Show notes" />
                            )}
                            <Preview
                              source={noteSource(detail, !!videoId)}
                              captions
                              onImage={(src, alt, caption) => setZoom({ src, alt, caption })}
                              onLink={(u) => void bridge.openUrl(u).catch(() => {})}
                              onAnchor={(h) => {
                                const at = seekOf(h);
                                if (at == null || !detail.enclosure) return;
                                if (audio.track?.url !== detail.enclosure.url)
                                  playTrack(trackOf(detail));
                                seek(at);
                              }}
                            />
                            {detail && isPicturePost(detail) && detail.url && (
                              <Button
                                icon={<Icon name="open" />}
                                onPress={() => void bridge.openUrl(detail.url).catch(() => {})}
                              >
                                {`View on ${hostOf(detail.url) || "the site"}`}
                              </Button>
                            )}
                            {videoId && (
                              <Button
                                icon={<Icon name="open" />}
                                onPress={() => void bridge.openUrl(detail.url).catch(() => {})}
                              >
                                Watch on YouTube
                              </Button>
                            )}
                          </>
                        )}
                        {!detail.content && !detail.enclosure && !detail.comments && detail.url && (
                          <>
                            <p>
                              This feed sends a summary, not the full post. Open the original to
                              read the rest.
                            </p>
                            <Button
                              icon={<Icon name="open" />}
                              onPress={() => void bridge.openUrl(detail.url).catch(() => {})}
                            >
                              {`Read on ${host(detail.url)}`}
                            </Button>
                          </>
                        )}
                      </div>
                      <div ref={endRef} className="rd-end">
                        {nextUnread ? (
                          <div className="rd-next">
                            <span className="rd-next-label">Next unread</span>
                            <Button variant="link" onPress={() => onOpen(nextUnread.id)}>
                              {headline(nextUnread)}
                            </Button>
                            <Kbd>Space</Kbd>
                          </div>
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
                <div className="rd-topbar">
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
                        <time
                          dateTime={detail.published}
                          title={new Date(detail.published).toLocaleString()}
                        >
                          {fullDate(detail.published)}
                        </time>
                      </>
                    )}
                    {detail.enclosure?.seconds ? (
                      <>
                        <span aria-hidden="true">·</span>
                        <span>{runtime(detail.enclosure.seconds)} listen</span>
                      </>
                    ) : (
                      minutesOf(detail.words) > 0 && (
                        <>
                          <span aria-hidden="true">·</span>
                          <span>{minutesOf(detail.words)} min read</span>
                        </>
                      )
                    )}
                    {!detail.content && !detail.enclosure && (
                      <span className="rd-badge">Summary only</span>
                    )}
                  </div>
                  <div className="rd-abar" role="toolbar" aria-label="Post actions">
                    <ReadingMenu prefs={prefs} onChange={setPrefs} />
                    {quotes.length > 0 && (
                      <Fab
                        pressed={showQuotes}
                        label={`Your quotes (${quotes.length})`}
                        title="Your quotes"
                        count={quotes.length}
                        onPress={() => setShowQuotes((v) => !v)}
                      >
                        <Icon name="quote" />
                      </Fab>
                    )}
                    {web && (
                      <IconButton
                        label="Show the post's text"
                        title="Back to the post"
                        onPress={() => {
                          setWebSrc("");
                          setWebFor("");
                        }}
                      >
                        <Icon name="text" />
                      </IconButton>
                    )}
                    {detail.url && (
                      <IconButton
                        label="Open in browser"
                        title="Open in your browser"
                        onPress={() =>
                          void bridge.openUrl((web && webSrc) || detail.url).catch(() => {})
                        }
                      >
                        <Icon name="open" />
                      </IconButton>
                    )}
                    {detail.url && (
                      <IconButton
                        label={saved.has(detail.url) ? "In your Library" : "Save to Library"}
                        title={saved.has(detail.url) ? "In your Library" : "Save to Library (S)"}
                        disabled={busy}
                        pressed={saved.has(detail.url)}
                        onPress={() => void saveToLibrary(detail)}
                      >
                        <Icon name="star" />
                      </IconButton>
                    )}
                    <IconButton
                      label={detail.read ? "Mark unread" : "Mark read"}
                      title={detail.read ? "Mark unread (M)" : "Mark read (M)"}
                      disabled={busy}
                      pressed={detail.read}
                      onPress={() => void toggleRead(detail)}
                    >
                      <Icon name="check" />
                    </IconButton>
                    <IconButton
                      label="Close post"
                      title="Close"
                      onPress={() => setClosedOn(itemId ?? "")}
                    >
                      <Icon name="close" />
                    </IconButton>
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
                        Pick one from the list, or press <Kbd>J</Kbd> to start from the top.
                      </>
                    ) : (
                      "New posts from the feeds you follow show up here."
                    )}
                  </p>
                </div>
              )
            )}
          </article>
          <Lightbox
            src={zoom.src}
            alt={zoom.alt}
            heading={detail?.title || (detail ? headline(detail) : "")}
            caption={zoom.caption}
            onClose={() => setZoom({ src: "", alt: "", caption: "" })}
          />
        </div>
      )}
      {reading && detail && list && (
        <div role="toolbar" aria-label="Reading" className="rd-readbar">
          <IconButton
            label="Previous post"
            title="Previous post (K)"
            disabled={at <= 0}
            onPress={() => go(at - 1)}
          >
            <Icon name="prev" />
          </IconButton>
          <span className="rd-readpos" aria-live="polite">
            {at + 1} / {list.length}
          </span>
          <IconButton
            label="Next post"
            title="Next post (J)"
            disabled={at < 0 || at >= list.length - 1}
            onPress={() => go(at + 1)}
          >
            <Icon name="next" />
          </IconButton>
          <span className="rd-readsep" aria-hidden="true" />
          <Button disabled={!nextUnread} onPress={() => nextUnread && onOpen(nextUnread.id)}>
            Next unread
          </Button>
          <Button
            size="small"
            icon={<Icon name="check" />}
            aria-pressed={detail.read}
            disabled={busy}
            onPress={() => void toggleRead(detail)}
          >
            {detail.read ? "Read" : "Mark read"}
          </Button>
          <span className="rd-readsep" aria-hidden="true" />
          <IconButton
            label="Leave reading mode"
            title="Leave reading mode (esc)"
            onPress={() => setReading(false)}
          >
            <Icon name="shrink" />
          </IconButton>
        </div>
      )}
      {selecting && picked.size > 0 && (
        <ActionBar label="Selection" lead={`${picked.size} selected`}>
          <Button
            disabled={busy}
            onPress={() => setPicked(allPicked ? new Set() : new Set((items ?? []).map(keyOf)))}
          >
            {allPicked ? "Select none" : "Select all"}
          </Button>
          <Button variant="primary" disabled={busy} onPress={() => void bulk(true)}>
            Mark read
          </Button>
          <Button disabled={busy} onPress={() => void bulk(false)}>
            Mark unread
          </Button>
          <Button disabled={busy} onPress={() => void bulkSave()}>
            Save to Library
          </Button>
          <Button size="small" variant="ghost" aria-label="Clear selection" onPress={clearPicks}>
            Clear <Kbd>esc</Kbd>
          </Button>
        </ActionBar>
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
          <Button
            variant="primary"
            icon={<Icon name="globe" />}
            onPress={() => onArticle(story.article)}
          >
            Read the article
          </Button>
        </div>
      )}
    </div>
  );
}
