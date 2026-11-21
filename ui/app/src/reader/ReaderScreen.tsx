import { useCallback, useEffect, useMemo, useState } from "react";
import { Preview } from "@pressroom/editor";
import {
  errorText,
  type Bridge,
  type FeedItem,
  type LibraryStatus,
  type FeedItemDetail,
  type Subscription,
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
}: ReaderScreenProps) {
  const [sources, setSources] = useState<Subscription[] | null>(null);
  const [items, setItems] = useState<FeedItem[] | null>(null);
  const [detail, setDetail] = useState<FeedItemDetail | null>(null);
  const [adding, setAdding] = useState(false);
  const [managing, setManaging] = useState(false);
  const [busy, setBusy] = useState(false);
  const [note, setNote] = useState<Note | null>(null);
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
  const open = items?.find((i) => i.id === itemId) ?? (itemId ? undefined : items?.[0]);
  useEffect(() => {
    if (items && !itemId && items[0]) onOpen(items[0].id);
  }, [items, itemId, onOpen]);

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
        if (!d.read) {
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
      const s = await bridge.saveItem({ url: d.url });
      setNote({ kind: "ok", text: `Saved “${s.title}” to the Library.` });
    });
  const reload = () => {
    void loadSources();
    void loadItems();
  };

  // J and K move through the list, M toggles read, S saves to the Library. Typing in a field ignores them.
  const at =
    items && open ? items.findIndex((x) => x.id === open.id && x.sourceId === open.sourceId) : -1;
  const go = (n: number) => {
    const next = items?.[n];
    if (next) onOpen(next.id);
  };
  useCommands([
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
      enabled: !!items && at < items.length - 1,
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

  if (!sources) return <p className="pr-status">{error || "Loading…"}</p>;
  const folders = [...new Set(sources.map((s) => s.folder).filter(Boolean))];

  const header = (
    <PageHeader
      title={managing ? "Feeds" : title}
      info={managing ? undefined : <span className="pr-header-note">{totalUnread}</span>}
      actions={
        <>
          {!managing && source && (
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
      {adding && sources.length > 0 && (
        <AddFeed
          bridge={bridge}
          folders={folders}
          onCancel={() => setAdding(false)}
          onAdded={(s) => {
            setAdding(false);
            setNote({ kind: "ok", text: `Following ${s.title}.` });
            reload();
          }}
        />
      )}
      {error && (
        <p role="alert" className="ctl-notice err">
          <Icon name="warn" />
          <span className="grow">{error}</span>
        </p>
      )}
      {note && (
        <div role="status" className={`rd-note ctl-notice ${note.kind === "ok" ? "info" : "warn"}`}>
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
        <div className="rd-panes">
          <section className="ctl-panel rd-plist" aria-label="Posts">
            <div className="rd-lh">
              <span>
                {all ? "All" : "Unread"}
                {items ? ` · ${items.length} shown` : ""}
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
            {items === null ? (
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
                {items.map((x) => {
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
          <article className="ctl-panel rd-art" aria-label="Article">
            {detail ? (
              <>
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
                    <div className="rd-src">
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
                      {!detail.content && <span className="rd-badge">Summary only</span>}
                    </div>
                    <h1>{detail.title}</h1>
                  </header>
                  <div className="rd-body">
                    <Preview
                      source={detail.content || detail.summary}
                      onLink={(u) => void bridge.openUrl(u).catch(() => {})}
                    />
                    {!detail.content && detail.url && (
                      <>
                        <p>
                          This feed sends a summary, not the full post. Open the original to read
                          the rest.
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
                </div>
                {sub && sub.kind !== "feed" && (
                  <Reactions
                    key={`${detail.sourceId}/${detail.id}`}
                    bridge={bridge}
                    sourceId={detail.sourceId}
                    itemId={detail.id}
                    onOpenSettings={onOpenSettings}
                  />
                )}
                <div className="rd-abar" role="toolbar" aria-label="Post actions">
                  {detail.url && (
                    <button
                      type="button"
                      className="ctl-btn"
                      onClick={() => void bridge.openUrl(detail.url).catch(() => {})}
                    >
                      <Icon name="open" /> Open original
                    </button>
                  )}
                  {detail.url && (
                    <button
                      type="button"
                      className="ctl-btn"
                      disabled={busy}
                      onClick={() => void saveToLibrary(detail)}
                    >
                      <Icon name="star" /> Save to Library
                    </button>
                  )}
                  <button
                    type="button"
                    className="ctl-btn"
                    disabled={busy}
                    onClick={() => void toggleRead(detail)}
                  >
                    <Icon name="check" /> {detail.read ? "Mark unread" : "Mark read"}
                  </button>
                  <kbd className="rd-keys" aria-hidden="true">
                    J K next · M read · S save
                  </kbd>
                </div>
              </>
            ) : (
              <p className="rd-lh">{items === null ? "" : "Choose a post."}</p>
            )}
          </article>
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
