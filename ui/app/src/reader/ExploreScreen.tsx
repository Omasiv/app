import { useCallback, useEffect, useMemo, useState } from "react";
import type { Bridge, ExploreFeed, ExploreList, ExplorePublication, ExploreSource, Subscription, SubscriptionKind } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { whenText } from "../library/badges";
import { usePublishReaderSources } from "./sources";
import { FeedTile } from "./FeedTile";
import { Icon } from "./icons";

export const DIRECTORY = "directory";
const SHOWN = 100;
const FOLLOW_ALL_MAX = 200;
const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
const host = (u: string) => u.replace(/^https?:\/\//, "").replace(/\/.*$/, "");

/** One row of either kind of list. */
interface Row {
  id: string;
  kind: SubscriptionKind;
  url: string;
  title: string;
  site: string;
  note?: string;
  category?: string;
  followed: boolean;
}

const fromFeed = (f: ExploreFeed): Row => ({ id: f.id, kind: f.kind, url: f.url, title: f.title || host(f.url), site: host(f.siteUrl || f.url), category: f.category, followed: f.followed });
const fromPublication = (p: ExplorePublication): Row => ({ id: p.id, kind: "standard-site", url: p.address, title: p.name, site: host(p.siteUrl), note: p.description, followed: p.followed });

export interface ExploreScreenProps {
  bridge: Bridge;
  /** An id from `listExploreSources`, or `DIRECTORY`; none = the first list. */
  source?: string;
  onSource(id: string): void;
}

/** Explore: curated lists of feeds and the Standard.site directory, fetched when opened (ADR 0043). */
export function ExploreScreen({ bridge, source, onSource }: ExploreScreenProps) {
  const [sources, setSources] = useState<ExploreSource[] | null>(null);
  const [error, setError] = useState("");
  const [subs, setSubs] = useState<Subscription[] | null>(null);
  const [repo, setRepo] = useState<Awaited<ReturnType<Bridge["getReaderRepo"]>> | null>(null);
  usePublishReaderSources(subs, repo?.set ? repo : null);

  const reloadSubs = useCallback(() => void bridge.listFeedSources().then(setSubs, () => {}), [bridge]);
  useEffect(() => {
    bridge.listExploreSources().then(setSources, (e) => setError(message(e)));
    bridge.getReaderRepo().then(setRepo, () => {});
    reloadSubs();
  }, [bridge, reloadSubs]);

  const groups = useMemo(() => {
    const g = new Map<string, ExploreSource[]>();
    for (const s of sources ?? []) g.set(s.group, [...(g.get(s.group) ?? []), s]);
    return [...g];
  }, [sources]);
  const current = source ?? sources?.[0]?.id ?? DIRECTORY;

  return (
    <div className="ex">
      <PageHeader title="Explore" />
      <div className="ex-panes">
        <nav className="ex-sources ctl-panel" aria-label="Lists">
          <button type="button" className="ex-src" aria-current={current === DIRECTORY ? "page" : undefined} onClick={() => onSource(DIRECTORY)}>
            <b>Standard.site</b><span>Publications on the atproto network</span>
          </button>
          {groups.map(([group, list]) => (
            <section key={group}>
              <h3 className="ex-group">{group}</h3>
              {list.map((s) => (
                <button key={s.id} type="button" className="ex-src" aria-current={current === s.id ? "page" : undefined} onClick={() => onSource(s.id)}>
                  <b>{s.title}</b>{s.description && <span>{s.description}</span>}
                </button>
              ))}
            </section>
          ))}
          {error && <p role="alert" className="ctl-msg">{error}</p>}
        </nav>
        <div className="ex-main ctl-panel">
          {!sources ? <p className="pr-status">Loading…</p>
            : current === DIRECTORY ? <Directory bridge={bridge} onFollowed={reloadSubs} />
            : <Collection key={current} bridge={bridge} id={current} onFollowed={reloadSubs} />}
        </div>
      </div>
    </div>
  );
}

function Collection({ bridge, id, onFollowed }: { bridge: Bridge; id: string; onFollowed(): void }) {
  const [list, setList] = useState<ExploreList | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const load = useCallback((refresh: boolean) => {
    setLoading(true);
    setError("");
    bridge.getExploreSource(id, refresh).then(setList, (e) => setError(message(e))).finally(() => setLoading(false));
  }, [bridge, id]);
  useEffect(() => load(false), [load]);

  const rows = useMemo(() => (list?.feeds ?? []).map(fromFeed), [list]);
  const setFollowed = (urls: string[]) => setList((l) => l && { ...l, feeds: l.feeds.map((f) => (urls.includes(f.url) ? { ...f, followed: true } : f)) });
  return (
    <>
      {list && <p className="ex-about"><b>{list.source.title}</b> {list.source.description}</p>}
      {list?.stale && (
        <p role="status" className="ctl-notice warn">Can't reach the list right now. Showing the copy from {whenText(list.fetchedAt)}.</p>
      )}
      {error && <p role="alert" className="ctl-notice err">{error} <button type="button" className="ctl-btn sm" onClick={() => load(true)}>Try again</button></p>}
      {loading && !list && !error && <p className="pr-status">Loading the list…</p>}
      {list && (
        <Browse
          rows={rows} bridge={bridge} what="feeds" loading={loading} onRefresh={() => load(true)}
          onFollowed={(urls) => { setFollowed(urls); onFollowed(); }}
        />
      )}
    </>
  );
}

function Directory({ bridge, onFollowed }: { bridge: Bridge; onFollowed(): void }) {
  const [pubs, setPubs] = useState<ExplorePublication[] | null>(null);
  const [next, setNext] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const more = useCallback((cursor: string) => {
    setLoading(true);
    setError("");
    bridge.exploreDirectory(cursor).then(
      (p) => { setPubs((all) => [...(all ?? []), ...p.publications]); setNext(p.next); },
      (e) => { setError(message(e)); setPubs((all) => all ?? []); },
    ).finally(() => setLoading(false));
  }, [bridge]);
  useEffect(() => more(""), [more]);

  const rows = useMemo(() => (pubs ?? []).map(fromPublication), [pubs]);
  return (
    <>
      <p className="ex-about"><b>Standard.site</b> Publications on the atproto network that chose to be listed. Following one reads its posts straight from its author's server.</p>
      {error && <p role="alert" className="ctl-notice err">{error} <button type="button" className="ctl-btn sm" onClick={() => more(next)}>Try again</button></p>}
      {!pubs && !error && <p className="pr-status">Loading publications…</p>}
      {pubs && (
        <Browse
          rows={rows} bridge={bridge} what="publications" loading={loading}
          onFollowed={(urls) => { setPubs((all) => (all ?? []).map((p) => (urls.includes(p.address) ? { ...p, followed: true } : p))); onFollowed(); }}
          footer={next ? <button type="button" className="ctl-btn" disabled={loading} onClick={() => more(next)}>{loading ? "Loading…" : "Load more publications"}</button> : null}
        />
      )}
    </>
  );
}

interface BrowseProps {
  rows: Row[];
  bridge: Bridge;
  what: string;
  loading: boolean;
  onRefresh?(): void;
  /** Called with the addresses just followed. */
  onFollowed(urls: string[]): void;
  footer?: React.ReactNode;
}

/** Search, category chips, rows with Follow, and following a selection. */
function Browse({ rows, bridge, what, loading, onRefresh, onFollowed, footer }: BrowseProps) {
  const [q, setQ] = useState("");
  const [category, setCategory] = useState("");
  const [picked, setPicked] = useState<Set<string>>(new Set());
  const [folder, setFolder] = useState("");
  const [limit, setLimit] = useState(SHOWN);
  const [busy, setBusy] = useState("");
  const [notice, setNotice] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});

  const categories = useMemo(() => [...new Set(rows.map((r) => r.category).filter((c): c is string => !!c))].sort(), [rows]);
  const shown = useMemo(() => {
    const n = q.trim().toLowerCase();
    return rows.filter((r) => (!category || r.category === category) && (!n || `${r.title} ${r.site} ${r.note ?? ""} ${r.category ?? ""}`.toLowerCase().includes(n)));
  }, [rows, q, category]);
  useEffect(() => setLimit(SHOWN), [q, category]);

  const input = (r: Row) => ({ kind: r.kind, url: r.url, title: r.title });
  const followOne = async (r: Row) => {
    setBusy(r.id);
    setErrors(({ [r.id]: _gone, ...rest }) => rest);
    try {
      await bridge.subscribe(input(r));
      onFollowed([r.url]);
    } catch (e) {
      setErrors((x) => ({ ...x, [r.id]: message(e) }));
    } finally {
      setBusy("");
    }
  };
  const followMany = async (list: Row[], into: string) => {
    setBusy("many");
    setNotice("");
    try {
      const n = await bridge.followFeeds(list.map(input), into);
      onFollowed(list.map((r) => r.url));
      setPicked(new Set());
      setNotice(n === 0 ? "You already follow those." : `Following ${n} ${n === 1 ? "feed" : "feeds"}. Their posts arrive on the next refresh.`);
    } catch (e) {
      setNotice(message(e));
    } finally {
      setBusy("");
    }
  };
  const toggle = (id: string) => setPicked((p) => { const n = new Set(p); n.has(id) ? n.delete(id) : n.add(id); return n; });
  const chosen = rows.filter((r) => picked.has(r.id) && !r.followed);
  const allInView = shown.filter((r) => !r.followed);

  return (
    <>
      <div className="ex-tools">
        <input className="ctl-inp" type="search" aria-label={`Search ${what}`} placeholder={`Search ${rows.length.toLocaleString()} ${what}`} value={q} onChange={(e) => setQ(e.target.value)} />
        {onRefresh && <button type="button" className="ctl-btn icon" aria-label="Refresh list" disabled={loading} onClick={onRefresh}><Icon name="refresh" /></button>}
      </div>
      {categories.length > 0 && (
        <div className="ex-chips" role="group" aria-label="Categories">
          <button type="button" aria-pressed={!category} onClick={() => setCategory("")}>All</button>
          {categories.map((c) => <button key={c} type="button" aria-pressed={category === c} onClick={() => setCategory(c)}>{c}</button>)}
        </div>
      )}
      {category && allInView.length > 0 && allInView.length <= FOLLOW_ALL_MAX && (
        <button type="button" className="ctl-btn sm ex-all" disabled={!!busy} onClick={() => void followMany(allInView, category)}>Follow all {allInView.length} in {category}</button>
      )}
      {notice && <p role="status" className="ctl-notice">{notice}</p>}
      {shown.length === 0 ? (
        <p className="pr-status">{rows.length === 0 ? `Nothing to show yet.` : `Nothing matches "${q}".`}</p>
      ) : (
        <ul className="ex-rows" aria-label={what}>
          {shown.slice(0, limit).map((r) => (
            <li key={r.id} className="ex-row">
              <input type="checkbox" aria-label={`Select ${r.title}`} disabled={r.followed} checked={picked.has(r.id)} onChange={() => toggle(r.id)} />
              <FeedTile title={r.title} />
              <span className="ex-text">
                <b>{r.title}</b>
                <span className="ex-sub">{r.site}{r.category ? ` · ${r.category}` : ""}</span>
                {r.note && <span className="ex-note">{r.note}</span>}
                {errors[r.id] && <span role="alert" className="ex-err">{errors[r.id]}</span>}
              </span>
              {r.followed
                ? <span className="ex-following"><Icon name="check" /> Following</span>
                : <button type="button" className="ctl-btn sm" disabled={!!busy} aria-label={`Follow ${r.title}`} onClick={() => void followOne(r)}>{busy === r.id ? "Following…" : "Follow"}</button>}
            </li>
          ))}
        </ul>
      )}
      {shown.length > limit && <button type="button" className="ctl-btn" onClick={() => setLimit((n) => n + SHOWN)}>Show more ({(shown.length - limit).toLocaleString()} left)</button>}
      {footer}
      {chosen.length > 0 && (
        <div className="ex-bar" role="group" aria-label="Follow selected">
          <input className="ctl-inp" aria-label="Folder" placeholder="Folder (optional)" value={folder} onChange={(e) => setFolder(e.target.value)} />
          <button type="button" className="ctl-cta" disabled={!!busy} onClick={() => void followMany(chosen, folder)}>Follow {chosen.length} selected</button>
          <button type="button" className="ctl-btn" onClick={() => setPicked(new Set())}>Clear</button>
        </div>
      )}
    </>
  );
}
