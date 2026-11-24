import { useCallback, useEffect, useMemo, useState } from "react";
import type {
  Bridge,
  ExploreFeed,
  ExploreList,
  ExploreSource,
  Subscription,
  SubscriptionKind,
} from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { whenText } from "../library/badges";
import { usePublishReaderSources } from "./sources";
import { FeedTile } from "./FeedTile";
import { Icon } from "./icons";
import { Busy, SkelRows } from "../loading";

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

const fromFeed = (f: ExploreFeed): Row => ({
  id: f.id,
  kind: f.kind,
  url: f.url,
  title: f.title || host(f.url),
  site: host(f.siteUrl || f.url),
  category: f.category,
  followed: f.followed,
});

export interface ExploreScreenProps {
  bridge: Bridge;
  /** An id from `listExploreSources`; none = the first list. */
  source?: string;
  onSource(id: string): void;
}

/** Explore: curated lists of feeds, fetched when opened (ADR 0043). */
export function ExploreScreen({ bridge, source, onSource }: ExploreScreenProps) {
  const [sources, setSources] = useState<ExploreSource[] | null>(null);
  const [error, setError] = useState("");
  const [subs, setSubs] = useState<Subscription[] | null>(null);
  const [repo, setRepo] = useState<Awaited<ReturnType<Bridge["getReaderRepo"]>> | null>(null);
  usePublishReaderSources(subs, repo?.set ? repo : null);

  const reloadSubs = useCallback(
    () => void bridge.listFeedSources().then(setSubs, () => {}),
    [bridge],
  );
  useEffect(() => {
    bridge.listExploreSources().then(setSources, (e) => setError(message(e)));
    bridge.getReaderRepo().then(setRepo, () => {});
    reloadSubs();
  }, [bridge, reloadSubs]);

  const [find, setFind] = useState("");
  const groups = useMemo(() => {
    const g = new Map<string, ExploreSource[]>();
    const q = find.trim().toLowerCase();
    const match = (s: ExploreSource) =>
      !q || `${s.title} ${s.description} ${s.group}`.toLowerCase().includes(q);
    for (const s of (sources ?? []).filter(match)) g.set(s.group, [...(g.get(s.group) ?? []), s]);
    return [...g];
  }, [sources, find]);
  // Nothing chosen: a first visit (nothing followed yet) gets the welcome; otherwise the first list opens.
  const welcome = !source && subs !== null && subs.length === 0;
  const current = source ?? (welcome ? "" : (sources?.[0]?.id ?? ""));
  const now = sources?.find((x) => x.id === current);

  return (
    <div className="ex">
      <PageHeader title="Explore" />
      <div className="ex-panes">
        <nav className="ex-lists ctl-panel" aria-label="Lists">
          <label className="ex-search ex-lsearch">
            <Icon name="search" />
            <span className="ex-vh">Search lists</span>
            <input
              type="search"
              placeholder="Search lists"
              value={find}
              onChange={(e) => setFind(e.target.value)}
            />
            {find && (
              <button
                type="button"
                className="ctl-btn sm icon"
                aria-label="Clear list search"
                onClick={() => setFind("")}
              >
                <Icon name="close" />
              </button>
            )}
          </label>
          <div className="ex-lscroll" role="listbox" aria-label="Curated lists">
            {sources && groups.length === 0 && (
              <p className="ex-none" role="presentation">
                No lists match "{find}".
              </p>
            )}
            {groups.map(([group, list]) => (
              <div key={group} role="presentation">
                <div className="ex-g" role="presentation">
                  {group}
                </div>
                {list.map((x) => (
                  <button
                    key={x.id}
                    type="button"
                    role="option"
                    aria-selected={current === x.id}
                    className="ex-card"
                    onClick={() => onSource(x.id)}
                  >
                    <span className="ex-lt">
                      <b>{x.title}</b>
                      <span className="ex-trio" aria-hidden="true">
                        <FeedTile title={x.title} />
                      </span>
                    </span>
                    {x.description && <span className="ex-ld">{x.description}</span>}
                  </button>
                ))}
              </div>
            ))}
          </div>
          {error && (
            <p role="alert" className="ctl-msg">
              {error}
            </p>
          )}
        </nav>
        <section className="ex-open ctl-panel" aria-label={now?.title ?? "Explore"}>
          {!sources ? (
            <SkelRows n={6} tile label="Loading" />
          ) : welcome ? (
            <Welcome sources={sources} onSource={onSource} />
          ) : (
            <Collection key={current} bridge={bridge} id={current} onFollowed={reloadSubs} />
          )}
        </section>
      </div>
    </div>
  );
}

const SUGGESTED = ["kagi-small-web", "topic-programming", "topic-photography"];

/** First visit: what a list is, and three places to start. */
function Welcome({ sources, onSource }: { sources: ExploreSource[]; onSource(id: string): void }) {
  const picks = SUGGESTED.map((id) => sources.find((x) => x.id === id)).filter(
    (x): x is ExploreSource => !!x,
  );
  return (
    <div className="ex-welcome">
      <h2>Find something to read</h2>
      <p>
        A list is a set of feeds someone has gathered around one subject. Open one on the left,
        follow the feeds you like, and their new posts show up in Unread. Following is free to undo,
        and nothing is followed until you choose it.
      </p>
      {picks.length > 0 && <div className="ex-hint">Three places people often start:</div>}
      <div className="ex-sugg">
        {picks.map((x) => (
          <div key={x.id} className="ex-sg">
            <div className="ex-lt">
              <b>{x.title}</b>
            </div>
            <span className="ex-ld">{x.description}</span>
            <button type="button" className="ctl-btn" onClick={() => onSource(x.id)}>
              Open list<span className="ex-vh"> {x.title}</span>
            </button>
          </div>
        ))}
      </div>
      <p className="ex-hint">Already know a site? Use Add feed and paste its address.</p>
    </div>
  );
}

function Collection({
  bridge,
  id,
  onFollowed,
}: {
  bridge: Bridge;
  id: string;
  onFollowed(): void;
}) {
  const [list, setList] = useState<ExploreList | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const load = useCallback(
    (refresh: boolean) => {
      setLoading(true);
      setError("");
      bridge
        .getExploreSource(id, refresh)
        .then(setList, (e) => setError(message(e)))
        .finally(() => setLoading(false));
    },
    [bridge, id],
  );
  useEffect(() => load(false), [load]);

  const rows = useMemo(() => (list?.feeds ?? []).map(fromFeed), [list]);
  const setFollowed = (urls: string[]) =>
    setList(
      (l) =>
        l && {
          ...l,
          feeds: l.feeds.map((f) => (urls.includes(f.url) ? { ...f, followed: true } : f)),
        },
    );
  if (error && !list) {
    return (
      <div className="ex-center">
        <div className="ex-emark" aria-hidden="true">
          <Icon name="warn" />
        </div>
        <h2>This list can't be opened</h2>
        <p role="alert">{error}</p>
        <button type="button" className="ctl-cta" onClick={() => load(true)}>
          Try again
        </button>
      </div>
    );
  }
  if (!list) return <SkelRows n={6} tile trail label="Loading the list" />;
  return (
    <>
      {list.stale && (
        <p role="status" className="ctl-notice warn">
          Can't reach the list right now. Showing the copy from {whenText(list.fetchedAt)}.{" "}
          <button
            type="button"
            className="ctl-btn sm"
            disabled={loading}
            onClick={() => load(true)}
          >
            Try again
          </button>
        </p>
      )}
      <Browse
        title={list.source.title}
        about={list.source.description}
        rows={rows}
        bridge={bridge}
        what="feeds"
        loading={loading}
        onFollowed={(urls) => {
          setFollowed(urls);
          onFollowed();
        }}
      />
    </>
  );
}

interface BrowseProps {
  title: string;
  about: string;
  rows: Row[];
  bridge: Bridge;
  what: string;
  loading: boolean;
  /** Called with the addresses just followed. */
  onFollowed(urls: string[]): void;
}

/** Search, category chips, rows with Follow, and following a selection. */
function Browse({ title, about, rows, bridge, what, loading, onFollowed }: BrowseProps) {
  const [q, setQ] = useState("");
  const [category, setCategory] = useState("");
  const [picked, setPicked] = useState<Set<string>>(new Set());
  const [folder, setFolder] = useState("");
  const [limit, setLimit] = useState(SHOWN);
  const [busy, setBusy] = useState("");
  const [notice, setNotice] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});

  const categories = useMemo(
    () => [...new Set(rows.map((r) => r.category).filter((c): c is string => !!c))].sort(),
    [rows],
  );
  const shown = useMemo(() => {
    const n = q.trim().toLowerCase();
    return rows.filter(
      (r) =>
        (!category || r.category === category) &&
        (!n ||
          `${r.title} ${r.site} ${r.note ?? ""} ${r.category ?? ""}`.toLowerCase().includes(n)),
    );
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
      setNotice(
        n === 0
          ? "You already follow those."
          : `Following ${n} ${n === 1 ? "feed" : "feeds"}. Their posts arrive on the next refresh.`,
      );
    } catch (e) {
      setNotice(message(e));
    } finally {
      setBusy("");
    }
  };
  const toggle = (id: string) =>
    setPicked((p) => {
      const n = new Set(p);
      n.has(id) ? n.delete(id) : n.add(id);
      return n;
    });
  const chosen = rows.filter((r) => picked.has(r.id) && !r.followed);

  const catCount = (c: string) => rows.filter((r) => r.category === c).length;
  const inCat = category ? rows.filter((r) => r.category === category) : [];
  const left = inCat.filter((r) => !r.followed);

  return (
    <>
      <div className="ex-h">
        <div className="ex-ht">
          <h2>{title}</h2>
          <span className="ex-cnt">
            {rows.length.toLocaleString()} {what}
          </span>
        </div>
        {about && <p className="ex-d">{about}</p>}
        <label className="ex-search">
          <Icon name="search" />
          <span className="ex-vh">Search {what}</span>
          <input
            type="search"
            placeholder={`Search ${rows.length.toLocaleString()} ${what}`}
            value={q}
            onChange={(e) => setQ(e.target.value)}
          />
          {q && (
            <button
              type="button"
              className="ctl-btn sm icon"
              aria-label="Clear search"
              onClick={() => setQ("")}
            >
              <Icon name="close" />
            </button>
          )}
        </label>
        {categories.length > 0 && (
          <div className="ex-chips" role="radiogroup" aria-label="Category">
            <button
              type="button"
              role="radio"
              aria-checked={!category}
              aria-label="All"
              onClick={() => setCategory("")}
            >
              All<span className="ex-c">{rows.length}</span>
            </button>
            {categories.map((c) => (
              <button
                key={c}
                type="button"
                role="radio"
                aria-checked={category === c}
                aria-label={c}
                onClick={() => setCategory(c)}
              >
                {c}
                <span className="ex-c">{catCount(c)}</span>
              </button>
            ))}
          </div>
        )}
      </div>
      <div className="ex-rows" role="list" aria-label={what} aria-busy={loading}>
        {category && left.length > 0 && left.length <= FOLLOW_ALL_MAX && (
          <div className="ex-followall">
            <span className="ex-grow">
              {category}: {inCat.length} feeds, {inCat.length - left.length} already followed.
            </span>
            <button
              type="button"
              className="ctl-btn"
              disabled={!!busy}
              onClick={() => void followMany(left, category)}
            >
              Follow all {left.length} in {category}
            </button>
          </div>
        )}
        {notice && (
          <p role="status" className="ctl-notice">
            {notice}
          </p>
        )}
        {shown.length === 0 && (
          <div className="ex-center">
            <h2>{rows.length === 0 ? "Nothing here yet" : `No feeds match "${q}"`}</h2>
            {rows.length > 0 && (
              <p>
                Searched titles, addresses and categories in all {rows.length.toLocaleString()}{" "}
                feeds. Try a shorter word, or paste the site's address into Add feed.
              </p>
            )}
            {q && (
              <button type="button" className="ctl-btn" onClick={() => setQ("")}>
                Clear search
              </button>
            )}
          </div>
        )}
        {shown.slice(0, limit).map((r) => (
          <div key={r.id} role="listitem" className={`ex-row${picked.has(r.id) ? " sel" : ""}`}>
            <button
              type="button"
              role="checkbox"
              className="ex-cbx"
              aria-checked={picked.has(r.id)}
              aria-disabled={r.followed}
              aria-label={`Select ${r.title}`}
              onClick={() => !r.followed && toggle(r.id)}
            >
              <i>{picked.has(r.id) && <Icon name="check" />}</i>
            </button>
            <FeedTile title={r.title} />
            <span className="ex-i">
              <b>{r.title}</b>
              <span className="ex-m">
                <span className="ctl-mono">{r.site}</span>
                {r.category ? ` · ${r.category}` : ""}
              </span>
              {r.note && <span className="ex-l">{r.note}</span>}
            </span>
            {r.followed ? (
              <span className="ex-following">
                <Icon name="check" />
                Following
              </span>
            ) : (
              <button
                type="button"
                className="ctl-btn ex-follow"
                disabled={!!busy}
                aria-label={`Follow ${r.title}`}
                onClick={() => void followOne(r)}
              >
                <Icon name="plus" />
                <Busy busy={!!(busy === r.id)} busyLabel="Following…" label="Follow" />
              </button>
            )}
            {errors[r.id] && (
              <div className="ex-ferr" role="alert">
                <Icon name="warn" />
                <span>{errors[r.id]}</span>
                <button type="button" className="ctl-btn sm" onClick={() => void followOne(r)}>
                  Try again
                </button>
              </div>
            )}
          </div>
        ))}
        {shown.length > limit && (
          <div className="ex-more">
            <button type="button" className="ctl-btn" onClick={() => setLimit((n) => n + SHOWN)}>
              Show more ({(shown.length - limit).toLocaleString()} left)
            </button>
          </div>
        )}
      </div>
      {chosen.length > 0 && (
        <div className="ex-sticky" role="region" aria-label="Selection">
          <b>{chosen.length} selected</b>
          <label className="ex-folder">
            <Icon name="folder" />
            <span className="ex-vh">Folder</span>
            <input
              placeholder="Folder (optional)"
              value={folder}
              onChange={(e) => setFolder(e.target.value)}
            />
          </label>
          <span className="ex-grow" />
          <button type="button" className="ctl-btn" onClick={() => setPicked(new Set())}>
            Clear
          </button>
          <button
            type="button"
            className="ctl-cta"
            disabled={!!busy}
            onClick={() => void followMany(chosen, folder)}
          >
            Follow {chosen.length} selected
          </button>
        </div>
      )}
    </>
  );
}
