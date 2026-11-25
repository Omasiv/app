import {
  Badge,
  Button,
  Divider,
  Field,
  Notice,
  Select,
  StatusBadge,
  Switch,
  Tabs,
  TextField,
  toast,
} from "@pressroom/components";
import { useEffect, useRef, useState } from "react";
import {
  errorText,
  type Bridge,
  type FeedOptions,
  type ReaderFilters,
  type Subscription,
} from "@pressroom/bridge";
import { Icon } from "./icons";
import { FeedTile, kindLabel } from "./FeedTile";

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

const DAYS = 86_400_000;
const clock = (d: Date) => d.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
const day = (d: Date) =>
  d.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });
/** "Today, 4:27 PM", "Yesterday, 9:05 AM", else "23 Nov 2026, 4:27 PM". */
function checkedAt(iso: string, now = new Date()): string {
  const d = new Date(iso);
  const days = Math.round(
    (new Date(now).setHours(0, 0, 0, 0) - new Date(d).setHours(0, 0, 0, 0)) / DAYS,
  );
  return `${days === 0 ? "Today" : days === 1 ? "Yesterday" : day(d)}, ${clock(d)}`;
}
/** "Today", "3 days ago · 23 Nov 2026", "2 months ago · 5 Sep 2026". */
function postedAt(iso: string, now = new Date()): string {
  const d = new Date(iso);
  const days = Math.floor((now.getTime() - d.getTime()) / DAYS);
  if (days < 1) return "Today";
  if (days === 1) return "Yesterday";
  const ago =
    days < 30
      ? `${days} days ago`
      : days < 365
        ? `${Math.floor(days / 30)} month${days < 60 ? "" : "s"} ago`
        : `${Math.floor(days / 365)} year${days < 730 ? "" : "s"} ago`;
  return `${ago} · ${day(d)}`;
}

/** One feed: who it is, its name and folder, how it is read and fetched, and unfollowing it. */
function FeedDetail({
  bridge,
  sub,
  folders,
  onChanged,
  fail,
}: {
  bridge: Bridge;
  sub: Subscription;
  folders: string[];
  onChanged(): void;
  fail(m: string): void;
}) {
  const [title, setTitle] = useState(sub.title);
  const [folder, setFolder] = useState(sub.folder);
  const [confirm, setConfirm] = useState(false);
  const [busy, setBusy] = useState(false);
  const dirty = title.trim() !== sub.title || folder.trim() !== sub.folder;
  const health = healthOf(sub);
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
  const setOpt = (o: Partial<FeedOptions>) =>
    void run(() => bridge.setFeedOptions(sub.id, { ...sub.options, ...o }));
  const listId = `folders-${sub.id}`;
  return (
    <article className="mf-detail" aria-label={sub.title}>
      <header className="mf-dh">
        <FeedTile title={sub.title} />
        <div className="mf-dt">
          <h2>{sub.title}</h2>
          <span className="mf-dm">
            {kindLabel(sub.kind)} · <span className="ctl-mono">{sub.url}</span>
          </span>
        </div>
        {dirty && (
          <span className="mf-dsave">
            <Button
              disabled={busy}
              onPress={() => {
                setTitle(sub.title);
                setFolder(sub.folder);
              }}
            >
              Revert
            </Button>
            <Button
              variant="primary"
              disabled={busy || !title.trim()}
              aria-label={`Save ${sub.title}`}
              onPress={() =>
                void run(() => bridge.updateSubscription(sub.id, title.trim(), folder.trim()))
              }
            >
              Save
            </Button>
          </span>
        )}
      </header>

      {sub.error && (
        <Notice kind="warn" title="The last fetch failed">
          {sub.errorStatus ? `The server answered HTTP ${sub.errorStatus}.` : `${sub.error}.`} Older
          posts are kept; it is tried again on the next refresh.
        </Notice>
      )}

      <div className="mf-fields">
        <Field label="Name">
          <TextField label="Name" hideLabel value={title} onChange={setTitle} />
        </Field>
        <Field label="Folder" help="Feeds with the same folder are grouped in the sidebar.">
          <TextField
            label="Folder"
            hideLabel
            value={folder}
            placeholder="No folder"
            onChange={setFolder}
            input={{ list: listId }}
          />
          <datalist id={listId}>
            {folders.map((f) => (
              <option key={f} value={f} />
            ))}
          </datalist>
        </Field>
        <Field
          label="Full article"
          help="Open its posts as the whole article from the site, not just what the feed sends."
          action={
            <Switch
              label="Open posts as the full article"
              hideLabel
              checked={sub.options.readable}
              disabled={busy}
              onChange={(v) => setOpt({ readable: v })}
            />
          }
        />
        <Field
          label="Pause"
          help="Stop checking this feed. What you have stays."
          action={
            <Switch
              label="Pause this feed"
              hideLabel
              checked={sub.options.paused}
              disabled={busy}
              onChange={(v) => setOpt({ paused: v })}
            />
          }
        />
        <Field label="Check">
          <Select
            label={`How often to check ${sub.title}`}
            hideLabel
            value={String(sub.options.everyMinutes)}
            disabled={busy || sub.options.paused}
            onChange={(v) => setOpt({ everyMinutes: Number(v) })}
            options={[
              ...(EVERY.some((x) => x.v === sub.options.everyMinutes)
                ? []
                : [
                    {
                      value: String(sub.options.everyMinutes),
                      label: `Every ${sub.options.everyMinutes} minutes`,
                    },
                  ]),
              ...EVERY.map((x) => ({ value: String(x.v), label: x.label })),
            ]}
          />
        </Field>
        <Field label="Last checked">
          <span className="mf-val">
            {sub.lastFetch ? checkedAt(sub.lastFetch) : "Not fetched yet"}
            {sub.error && sub.lastFetch && <Badge state="error">Failed</Badge>}
          </span>
        </Field>
        <Field label="Last post">
          <span className="mf-val">
            {sub.lastPost ? postedAt(sub.lastPost) : "No posts yet"}
            {health && !sub.error && <Badge state="warn">{health}</Badge>}
          </span>
        </Field>
      </div>

      <div className="mf-danger">
        {confirm ? (
          <div className="mf-confirm" role="alert">
            <span>
              <b>Unfollow {sub.title}?</b> Its posts and read marks leave this device.
            </span>
            <Button onPress={() => setConfirm(false)}>Keep</Button>
            <Button
              variant="danger"
              disabled={busy}
              aria-label={`Confirm unfollow ${sub.title}`}
              onPress={() => void run(() => bridge.unsubscribe(sub.id))}
            >
              Unfollow
            </Button>
          </div>
        ) : (
          <Button variant="dangerQuiet" disabled={busy} onPress={() => setConfirm(true)}>
            Unfollow
          </Button>
        )}
      </div>
    </article>
  );
}

type Pane = "feeds" | "filters" | "opml";

/** The subscriptions: rename, move to a folder, options, unfollow; filters; OPML in and out. */
export function ManageFeeds({
  bridge,
  sources,
  onChanged,
  onClose,
  onAdd,
}: {
  bridge: Bridge;
  sources: Subscription[];
  onChanged(): void;
  onClose(): void;
  /** Opens the Add a feed dialog. */
  onAdd?(): void;
}) {
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [paste, setPaste] = useState<string | null>(null);
  const file = useRef<HTMLInputElement>(null);
  const [exported, setExported] = useState<string | null>(null);
  const [attention, setAttention] = useState(false);
  const [pane, setPane] = useState<Pane>("feeds");
  const [sel, setSel] = useState("");
  const [q, setQ] = useState("");
  const needs = sources.filter((s) => healthOf(s));
  const term = q.trim().toLowerCase();
  const shown = (attention && needs.length > 0 ? needs : sources).filter(
    (s) => !term || `${s.title} ${s.url} ${s.folder}`.toLowerCase().includes(term),
  );
  const current = shown.find((s) => s.id === sel) ?? shown[0];
  const folders = [...new Set(sources.map((s) => s.folder).filter(Boolean))].sort();
  const groups = [
    ...folders.map((f) => [f, shown.filter((s) => s.folder === f)] as const),
    ["", shown.filter((s) => !s.folder)] as const,
  ].filter(([, list]) => list.length > 0);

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
    <section aria-label="Manage feeds" className="rd-manage">
      <div className="rd-mh">
        <Tabs
          id="pr-feeds"
          label="Manage feeds"
          value={pane}
          onChange={setPane}
          tabs={[
            { value: "feeds", label: "Feeds", count: sources.length },
            { value: "filters", label: "Filters" },
            { value: "opml", label: "Import / export" },
          ]}
        />
        <span className="grow" />
        {onAdd && (
          <Button variant="primary" icon={<Icon name="plus" />} onPress={onAdd}>
            Add feed
          </Button>
        )}
        <Button onPress={onClose}>Done</Button>
      </div>
      {error && <Notice kind="error">{error}</Notice>}
      {message && <Notice kind="success">{message}</Notice>}

      {pane === "feeds" && (
        <div className="mf">
          <nav className="mf-list" aria-label="Feeds">
            <div className="mf-search">
              <TextField
                label="Search feeds"
                hideLabel
                type="search"
                value={q}
                placeholder={`Search ${sources.length} feeds`}
                onChange={setQ}
              />
            </div>
            {needs.length > 0 && (
              <div className="mf-attn">
                <Button
                  size="small"
                  icon={<Icon name="warn" />}
                  aria-pressed={attention}
                  onPress={() => setAttention((v) => !v)}
                >
                  {`${needs.length} need${needs.length === 1 ? "s" : ""} a look`}
                </Button>
              </div>
            )}
            {term && shown.length === 0 && <p className="mf-none">No feeds match “{q.trim()}”.</p>}
            {groups.map(([folder, list]) => (
              <div key={folder || "none"} className="mf-group">
                <Divider title={folder || "No folder"} />
                <ul>
                  {list.map((s) => (
                    <li key={s.id}>
                      <button
                        type="button"
                        className="mf-item"
                        aria-current={s.id === current?.id ? "true" : undefined}
                        onClick={() => setSel(s.id)}
                      >
                        <FeedTile title={s.title} />
                        <span className="mf-name">{s.title}</span>
                        {healthOf(s) ? (
                          <StatusBadge state={s.error ? "error" : "warn"}>
                            {healthOf(s)}
                          </StatusBadge>
                        ) : s.options.paused ? (
                          <StatusBadge state="neutral">Paused</StatusBadge>
                        ) : null}
                      </button>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </nav>
          <div className="mf-pane">
            {current && (
              <FeedDetail
                key={`${current.id}:${current.title}:${current.folder}:${JSON.stringify(current.options)}`}
                bridge={bridge}
                sub={current}
                folders={folders}
                onChanged={onChanged}
                fail={setError}
              />
            )}
          </div>
        </div>
      )}

      {pane === "filters" && (
        <div className="mf-tab">
          <Filters bridge={bridge} onChanged={onChanged} fail={setError} />
        </div>
      )}

      {pane === "opml" && (
        <div className="mf-tab">
          <section className="rd-opml" aria-label="OPML">
            <span className="ctl-muted">
              Move your feeds between readers. Import adds to what you follow; nothing is removed.
            </span>
            <div className="row">
              <Button onPress={() => file.current?.click()}>Import file…</Button>
              <input
                ref={file}
                type="file"
                accept=".opml,.xml,text/xml"
                className="lib-vh"
                tabIndex={-1}
                aria-label="OPML file"
                onChange={(e) => {
                  const f = e.target.files?.[0];
                  if (f) void f.text().then(doImport);
                  e.target.value = "";
                }}
              />
              <Button
                onPress={() => setPaste(paste === null ? "" : null)}
                aria-expanded={paste !== null}
              >
                Paste OPML
              </Button>
              <Button
                onPress={() =>
                  exported === null
                    ? void bridge
                        .exportSubscriptions()
                        .then(setExported, (e) => setError(errorText(e)))
                    : setExported(null)
                }
                aria-expanded={exported !== null}
              >
                Export
              </Button>
            </div>
            {paste !== null && (
              <>
                <textarea
                  className="ctl-ta"
                  value={paste}
                  onChange={(e) => setPaste(e.target.value)}
                  placeholder={'<opml version="2.0">…'}
                  aria-label="Paste OPML"
                  rows={6}
                  autoFocus
                />
                <div>
                  <Button
                    variant="primary"
                    disabled={!paste.trim()}
                    onPress={() => void doImport(paste)}
                  >
                    Import
                  </Button>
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
                  <Button
                    onPress={() =>
                      void navigator.clipboard?.writeText(exported).then(
                        () => void toast({ title: "Copied", kind: "success" }),
                        () => {},
                      )
                    }
                  >
                    Copy
                  </Button>
                </div>
              </>
            )}
          </section>
        </div>
      )}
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
        <Button variant="primary" disabled={busy || !dirty} onPress={() => void save()}>
          Save filters
        </Button>
        {done && !dirty && <Badge state="published">Saved</Badge>}
      </div>
    </section>
  );
}
