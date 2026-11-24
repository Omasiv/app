import { toast } from "@pressroom/components";
import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type FeedOptions,
  type ReaderFilters,
  type Subscription,
} from "@pressroom/bridge";
import { Icon } from "./icons";

const DAY = 86_400_000;
/** Why a feed needs a look: it's failing, or it hasn't posted in three months. "" = it's fine. */
export function healthOf(sub: Subscription, now = Date.now()): string {
  if (sub.error) return "Failing";
  if (sub.lastPost) {
    const days = (now - Date.parse(sub.lastPost)) / DAY;
    if (days > 90) {
      const months = Math.floor(days / 30);
      return months >= 12 ? `Quiet for ${Math.floor(months / 12)}y` : `Quiet for ${months} months`;
    }
  }
  return "";
}

const EVERY: { v: number; label: string }[] = [
  { v: 0, label: "Every refresh" },
  { v: 60, label: "Hourly" },
  { v: 360, label: "Every 6 hours" },
  { v: 1440, label: "Daily" },
  { v: 10080, label: "Weekly" },
];

const KIND: Record<string, string> = {
  feed: "Feed",
  bluesky: "Bluesky",
  "standard-site": "Standard.site",
};
const at = (iso: string) =>
  iso ? new Date(iso).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" }) : "";

function Row({
  bridge,
  sub,
  onChanged,
  fail,
}: {
  bridge: Bridge;
  sub: Subscription;
  onChanged(): void;
  fail(m: string): void;
}) {
  const [title, setTitle] = useState(sub.title);
  const [folder, setFolder] = useState(sub.folder);
  const [confirm, setConfirm] = useState(false);
  const [busy, setBusy] = useState(false);
  const dirty = title.trim() !== sub.title || folder.trim() !== sub.folder;
  const health = healthOf(sub);
  const setOpt = (o: Partial<FeedOptions>) =>
    void run(() => bridge.setFeedOptions(sub.id, { ...sub.options, ...o }));
  const run = async (f: () => Promise<void>) => {
    setBusy(true);
    try {
      await f();
      onChanged();
    } catch (e) {
      fail(errorText(e));
    } finally {
      setBusy(false);
      setConfirm(false);
    }
  };
  return (
    <li className="rd-mrow">
      <div>
        <span className="ctl-flab">Name</span>
        <input
          className="ctl-inp"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          aria-label={`Name of ${sub.title}`}
        />
      </div>
      <div>
        <span className="ctl-flab">Folder</span>
        <input
          className="ctl-inp"
          value={folder}
          onChange={(e) => setFolder(e.target.value)}
          placeholder="No folder"
          aria-label={`Folder of ${sub.title}`}
        />
      </div>
      <div className="acts">
        <button
          type="button"
          className="ctl-btn"
          disabled={busy || !dirty}
          onClick={() =>
            void run(() => bridge.updateSubscription(sub.id, title.trim(), folder.trim()))
          }
          aria-label={`Save ${sub.title}`}
        >
          Save
        </button>
        <button
          type="button"
          className="ctl-btn danger"
          disabled={busy}
          onClick={() => setConfirm(true)}
          aria-label={`Unfollow ${sub.title}`}
        >
          Unfollow
        </button>
      </div>
      <div className="rd-mopts" role="group" aria-label={`Options for ${sub.title}`}>
        <label className="rd-mopt">
          <input
            type="checkbox"
            checked={sub.options.readable}
            disabled={busy}
            onChange={(e) => setOpt({ readable: e.target.checked })}
          />
          Open posts as the full article
        </label>
        <label className="rd-mopt">
          <input
            type="checkbox"
            checked={sub.options.paused}
            disabled={busy}
            onChange={(e) => setOpt({ paused: e.target.checked })}
          />
          Pause
        </label>
        <label className="rd-mopt">
          Check
          <select
            className="ctl-inp sm"
            value={sub.options.everyMinutes}
            disabled={busy || sub.options.paused}
            aria-label={`How often to check ${sub.title}`}
            onChange={(e) => setOpt({ everyMinutes: Number(e.target.value) })}
          >
            {EVERY.some((x) => x.v === sub.options.everyMinutes) ? null : (
              <option value={sub.options.everyMinutes}>
                Every {sub.options.everyMinutes} minutes
              </option>
            )}
            {EVERY.map((x) => (
              <option key={x.v} value={x.v}>
                {x.label}
              </option>
            ))}
          </select>
        </label>
      </div>
      <div className="info">
        {health && <span className={`rd-health${sub.error ? " bad" : ""}`}>{health}</span>}
        {sub.options.paused && <span className="rd-health">Paused</span>}
        <span className={`ctl-kind ${sub.kind}`}>{KIND[sub.kind] ?? sub.kind}</span>
        <span className="ctl-mono">{sub.url}</span>
        {sub.lastFetch && (
          <span>
            · {sub.error ? "last tried" : "fetched"} {at(sub.lastFetch)}
          </span>
        )}
        {sub.lastPost && <span>· last post {new Date(sub.lastPost).toLocaleDateString()}</span>}
      </div>
      {sub.error && (
        <div className="errl">
          <Icon name="warn" />
          Last fetch failed{sub.errorStatus ? `: HTTP ${sub.errorStatus}` : ""}
          {sub.errorStatus ? "" : `: ${sub.error}`}
        </div>
      )}
      {confirm && (
        <div className="conf" role="alert">
          <span className="grow">
            <b>Unfollow {sub.title}?</b> Its posts and read marks leave this device.
          </span>
          <button type="button" className="ctl-btn sm" onClick={() => setConfirm(false)}>
            Keep
          </button>
          <button
            type="button"
            className="ctl-btn sm dangerf"
            disabled={busy}
            onClick={() => void run(() => bridge.unsubscribe(sub.id))}
            aria-label={`Confirm unfollow ${sub.title}`}
          >
            Unfollow
          </button>
        </div>
      )}
    </li>
  );
}

/** The subscriptions: rename, move to a folder, unfollow; bring feeds in from, or take them out as, OPML. */
export function ManageFeeds({
  bridge,
  sources,
  onChanged,
  onClose,
}: {
  bridge: Bridge;
  sources: Subscription[];
  onChanged(): void;
  onClose(): void;
}) {
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [paste, setPaste] = useState<string | null>(null);
  const [exported, setExported] = useState<string | null>(null);
  const [attention, setAttention] = useState(false);
  const needs = sources.filter((s) => healthOf(s));
  const shown = attention ? needs : sources;

  const doImport = async (opml: string) => {
    setError("");
    setMessage("");
    try {
      const n = await bridge.importSubscriptions(opml);
      setMessage(
        n
          ? `Added ${n} feed${n > 1 ? "s" : ""}. Refresh to fetch their posts.`
          : "Nothing new: you already follow these.",
      );
      setPaste(null);
      onChanged();
    } catch (e) {
      setError(errorText(e));
    }
  };
  return (
    <section aria-label="Manage feeds" className="ctl-panel rd-manage">
      <div className="rd-mh">
        <h2>Manage feeds</h2>
        <span className="ctl-muted grow">
          {sources.length} feed{sources.length === 1 ? "" : "s"}
        </span>
        {needs.length > 0 && (
          <button
            type="button"
            className="ctl-btn sm"
            aria-pressed={attention}
            onClick={() => setAttention((v) => !v)}
          >
            <Icon name="warn" /> {needs.length} need{needs.length === 1 ? "s" : ""} a look
          </button>
        )}
        <button type="button" className="ctl-btn sm" onClick={onClose}>
          Done
        </button>
      </div>
      {error && (
        <p role="alert" className="ctl-notice err" style={{ margin: "6px 14px 0" }}>
          <Icon name="warn" />
          <span className="grow">{error}</span>
        </p>
      )}
      {message && (
        <p role="status" className="ctl-notice info" style={{ margin: "6px 14px 0" }}>
          <Icon name="check" />
          <span className="grow">{message}</span>
        </p>
      )}
      <div className="rd-mscroll">
        <ul className="rd-mlist" aria-label="Subscriptions">
          {shown.map((s) => (
            <Row
              key={`${s.id}:${s.title}:${s.folder}:${JSON.stringify(s.options)}`}
              bridge={bridge}
              sub={s}
              onChanged={onChanged}
              fail={setError}
            />
          ))}
        </ul>
        <Filters bridge={bridge} onChanged={onChanged} fail={setError} />
        <section className="rd-opml" aria-label="OPML">
          <h3>OPML</h3>
          <span className="ctl-muted">
            Move your feeds between readers. Import adds to what you follow; nothing is removed.
          </span>
          <div className="row">
            <label className="ctl-btn" style={{ position: "relative" }}>
              Import file…
              <input
                type="file"
                accept=".opml,.xml,text/xml"
                className="lib-vh"
                aria-label="OPML file"
                onChange={(e) => {
                  const f = e.target.files?.[0];
                  if (f) void f.text().then(doImport);
                  e.target.value = "";
                }}
              />
            </label>
            <button
              type="button"
              className="ctl-btn"
              onClick={() => setPaste(paste === null ? "" : null)}
              aria-expanded={paste !== null}
            >
              Paste OPML
            </button>
            <button
              type="button"
              className="ctl-btn"
              onClick={() =>
                exported === null
                  ? void bridge
                      .exportSubscriptions()
                      .then(setExported, (e) => setError(errorText(e)))
                  : setExported(null)
              }
              aria-expanded={exported !== null}
            >
              Export
            </button>
          </div>
          {paste !== null && (
            <>
              <textarea
                className="ctl-ta"
                value={paste}
                onChange={(e) => setPaste(e.target.value)}
                placeholder={'<opml version="2.0">…'}
                aria-label="Paste OPML"
                rows={3}
                autoFocus
              />
              <div>
                <button
                  type="button"
                  className="ctl-cta"
                  disabled={!paste.trim()}
                  onClick={() => void doImport(paste)}
                >
                  Import
                </button>
              </div>
            </>
          )}
          {exported !== null && (
            <>
              <div
                className="rd-code"
                tabIndex={0}
                role="textbox"
                aria-readonly="true"
                aria-label="Exported OPML"
              >
                {exported}
              </div>
              <div className="row">
                <button
                  type="button"
                  className="ctl-btn"
                  onClick={() =>
                    void navigator.clipboard?.writeText(exported).then(
                      () => void toast({ title: "Copied", kind: "success" }),
                      () => {},
                    )
                  }
                >
                  Copy
                </button>
              </div>
            </>
          )}
        </section>
      </div>
    </section>
  );
}

const lines = (s: string) =>
  s
    .split(/[\n,]/)
    .map((x) => x.trim())
    .filter(Boolean);

/** Mute filters: posts with these words or from these sites are hidden everywhere, on every device. */
function Filters({
  bridge,
  onChanged,
  fail,
}: {
  bridge: Bridge;
  onChanged(): void;
  fail(m: string): void;
}) {
  const [cur, setCur] = useState<ReaderFilters | null>(null);
  const [words, setWords] = useState("");
  const [domains, setDomains] = useState("");
  const [min, setMin] = useState("");
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(false);
  const fill = (f: ReaderFilters) => {
    setCur(f);
    setWords(f.words.join(", "));
    setDomains(f.domains.join(", "));
    setMin(f.minHNPoints ? String(f.minHNPoints) : "");
  };
  useEffect(() => {
    bridge.getReaderFilters().then(fill, (e) => fail(errorText(e)));
  }, [bridge]); // eslint-disable-line react-hooks/exhaustive-deps
  const next: ReaderFilters = {
    words: lines(words),
    domains: lines(domains),
    minHNPoints: Math.max(0, Number(min) || 0),
  };
  const dirty = !!cur && JSON.stringify(next) !== JSON.stringify(cur);
  const save = async () => {
    setBusy(true);
    try {
      await bridge.saveReaderFilters(next);
      fill(await bridge.getReaderFilters());
      setDone(true);
      onChanged();
    } catch (e) {
      fail(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="rd-opml rd-filters" aria-label="Filters">
      <h3>Filters</h3>
      <span className="ctl-muted">
        Hide posts everywhere in the Reader, on every device. Words match whole words in a post's
        title and summary; sites include their subdomains.
      </span>
      <label>
        <span className="ctl-flab">Hide posts with these words</span>
        <input
          className="ctl-inp"
          value={words}
          placeholder="crypto, giveaway"
          onChange={(e) => (setWords(e.target.value), setDone(false))}
        />
      </label>
      <label>
        <span className="ctl-flab">Hide posts linking to these sites</span>
        <input
          className="ctl-inp"
          value={domains}
          placeholder="example.com, medium.com"
          onChange={(e) => (setDomains(e.target.value), setDone(false))}
        />
      </label>
      <label>
        <span className="ctl-flab">Hide Hacker News stories under this many points</span>
        <input
          className="ctl-inp"
          inputMode="numeric"
          value={min}
          placeholder="Show all"
          onChange={(e) => (setMin(e.target.value.replace(/\D/g, "")), setDone(false))}
        />
      </label>
      <div className="row">
        <button
          type="button"
          className="ctl-cta"
          disabled={busy || !dirty}
          onClick={() => void save()}
        >
          Save filters
        </button>
        {done && !dirty && (
          <span className="ctl-msg ok" role="status">
            <Icon name="check" /> Saved
          </span>
        )}
      </div>
    </section>
  );
}
