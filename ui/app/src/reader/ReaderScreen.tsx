import { useCallback, useEffect, useMemo, useState } from "react";
import { Preview } from "@pressroom/editor";
import { errorText, type Bridge, type FeedItem, type FeedItemDetail, type Subscription } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { whenText } from "../library/badges";
import { usePublishReaderSources } from "./sources";
import { AddFeed } from "./AddFeed";
import { ManageFeeds } from "./ManageFeeds";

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
}

/** Posts from the feeds you follow: a list and the open post. Account-wide, not per site. */
export function ReaderScreen({ bridge, source, folder, itemId, all, generation = 0, onOpen, onView }: ReaderScreenProps) {
  const [sources, setSources] = useState<Subscription[] | null>(null);
  const [items, setItems] = useState<FeedItem[] | null>(null);
  const [detail, setDetail] = useState<FeedItemDetail | null>(null);
  const [adding, setAdding] = useState(false);
  const [managing, setManaging] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  const loadSources = useCallback(() => bridge.listFeedSources().then(setSources, (e) => setError(errorText(e))), [bridge]);
  const loadItems = useCallback(
    () => bridge.listFeedItems({ sourceId: source, folder, unreadOnly: !all }).then(setItems, (e) => setError(errorText(e))),
    [bridge, source, folder, all],
  );
  useEffect(() => void loadSources(), [loadSources, generation]);
  useEffect(() => void loadItems(), [loadItems, generation]);
  usePublishReaderSources(sources);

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
          setItems((cur) => cur?.map((x) => (x.id === d.id && x.sourceId === d.sourceId ? { ...x, read: true } : x)) ?? cur);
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
    setMessage("");
    try {
      await f();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const refresh = () =>
    run(async () => {
      const res = await bridge.refreshFeeds(source ? [source] : undefined);
      const failed = res.filter((r) => r.error).length;
      const added = res.reduce((n, r) => n + r.added, 0);
      setMessage(failed ? `${failed} feed${failed > 1 ? "s" : ""} couldn't be fetched.` : added ? `${added} new post${added > 1 ? "s" : ""}.` : "Up to date.");
      await Promise.all([loadSources(), loadItems()]);
    });
  const markAllRead = () =>
    run(async () => {
      await bridge.markFeedsRead(source ?? "", folder ?? "");
      await Promise.all([loadSources(), loadItems()]);
    });
  const toggleRead = (d: FeedItemDetail) =>
    run(async () => {
      await bridge.markFeedItem(d.sourceId, d.id, !d.read);
      setDetail({ ...d, read: !d.read });
      setItems((cur) => cur?.map((x) => (x.id === d.id && x.sourceId === d.sourceId ? { ...x, read: !d.read } : x)) ?? cur);
      await loadSources();
    });
  const saveToLibrary = (d: FeedItemDetail) =>
    run(async () => {
      const s = await bridge.saveItem({ url: d.url });
      setMessage(`Saved “${s.title}” to the Library.`);
    });

  if (!sources) return <p className="pr-status">{error || "Loading…"}</p>;

  const folders = [...new Set(sources.map((s) => s.folder).filter(Boolean))];
  if (sources.length === 0) {
    return (
      <section aria-label="Reader" className="lib rd">
        <PageHeader title="Reader" />
        <div className="lib-panel rd-empty">
          <h2>Follow your first feed</h2>
          <p className="pr-muted">Paste a site, a feed address or a Bluesky handle. Your subscriptions stay on this device until you connect a repository in Settings.</p>
          <AddFeed bridge={bridge} folders={[]} onAdded={() => { void loadSources(); void loadItems(); }} />
        </div>
      </section>
    );
  }

  return (
    <section aria-label="Reader" className="lib rd">
      <PageHeader
        title={title} info={<span className="pr-header-note">{totalUnread} unread</span>}
        actions={
          <>
            <span className="lib-hseg" role="group" aria-label="Show">
              <button type="button" aria-pressed={!all} onClick={() => onView(false)}>Unread</button>
              <button type="button" aria-pressed={all} onClick={() => onView(true)}>All</button>
            </span>
            <button type="button" disabled={busy} onClick={() => void markAllRead()}>Mark all read</button>
            <button type="button" disabled={busy} onClick={() => void refresh()} aria-label="Refresh">Refresh</button>
            <button type="button" onClick={() => setManaging((v) => !v)} aria-pressed={managing}>Manage</button>
            <button type="button" className="pr-primary" onClick={() => setAdding((v) => !v)}>Add feed</button>
          </>
        }
      />
      {adding && <AddFeed bridge={bridge} folders={folders} onCancel={() => setAdding(false)} onAdded={(s) => { setAdding(false); setMessage(`Following ${s.title}.`); void loadSources(); void loadItems(); }} />}
      {error && <p role="alert" className="pr-error">{error}</p>}
      {message && <p role="status" className="lib-msg ok">{message}</p>}
      {current?.error && <p role="alert" className="pr-error">Last fetch of {current.title} failed{current.errorStatus ? ` (${current.errorStatus})` : ""}: {current.error}</p>}

      {managing ? (
        <ManageFeeds bridge={bridge} sources={sources} onClose={() => setManaging(false)} onChanged={() => { void loadSources(); void loadItems(); }} />
      ) : (
      <div className="lib-split">
        <div className="lib-panel lib-list">
          {items === null ? (
            <p className="pr-status">Loading posts…</p>
          ) : items.length === 0 ? (
            <div className="lib-empty">
              <h2>{all ? "No posts yet" : "All caught up"}</h2>
              <p>{all ? "Refresh to fetch the latest posts." : "No unread posts here."}</p>
            </div>
          ) : (
            <ul aria-label="Posts" className="lib-rows">
              {items.map((x) => (
                <li key={`${x.sourceId}/${x.id}`}>
                  <button type="button" className={`lib-row rd-row${x.read ? " read" : ""}${open && x.id === open.id && x.sourceId === open.sourceId ? " on" : ""}`} onClick={() => onOpen(x.id)} aria-current={open?.id === x.id && open.sourceId === x.sourceId ? "true" : undefined}>
                    <span className="lib-t">{!x.read && <span className="rd-dot" role="img" aria-label="Unread" />}{x.title}</span>
                    <span className="lib-meta"><span>{x.sourceTitle}</span><span aria-hidden="true">·</span><span>{x.published ? whenText(x.published) : ""}</span></span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
        <div className="lib-panel lib-detail">
          {detail ? (
            <article className="rd-article" aria-label={detail.title}>
              <h2>{detail.title}</h2>
              <p className="rd-src">
                <span>{detail.sourceTitle}</span>
                {detail.author && <span>· {detail.author}</span>}
                {detail.published && <span>· {whenText(detail.published)}</span>}
              </p>
              <Preview source={detail.content || detail.summary} onLink={(u) => void bridge.openUrl(u).catch(() => {})} />
              <div className="rd-respond" role="toolbar" aria-label="Post actions">
                {detail.url && <button type="button" className="lib-btn" onClick={() => void bridge.openUrl(detail.url).catch(() => {})}>Open original ↗</button>}
                {detail.url && <button type="button" className="lib-btn" disabled={busy} onClick={() => void saveToLibrary(detail)}>Save to Library</button>}
                <button type="button" className="lib-btn" disabled={busy} onClick={() => void toggleRead(detail)}>{detail.read ? "Mark unread" : "Mark read"}</button>
              </div>
            </article>
          ) : (
            <p className="pr-muted lib-none">{items && items.length ? "Choose a post." : ""}</p>
          )}
        </div>
      </div>
      )}
    </section>
  );
}
