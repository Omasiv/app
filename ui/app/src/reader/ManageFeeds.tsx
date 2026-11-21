import { useState } from "react";
import { errorText, type Bridge, type Subscription } from "@pressroom/bridge";
import { Icon } from "./icons";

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
      <div className="info">
        <span className={`ctl-kind ${sub.kind}`}>{KIND[sub.kind] ?? sub.kind}</span>
        <span className="ctl-mono">{sub.url}</span>
        {sub.lastFetch && (
          <span>
            · {sub.error ? "last tried" : "fetched"} {at(sub.lastFetch)}
          </span>
        )}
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
  const [copied, setCopied] = useState(false);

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
          {sources.map((s) => (
            <Row
              key={`${s.id}:${s.title}:${s.folder}`}
              bridge={bridge}
              sub={s}
              onChanged={onChanged}
              fail={setError}
            />
          ))}
        </ul>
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
                      () => setCopied(true),
                      () => {},
                    )
                  }
                >
                  {copied ? "Copied" : "Copy"}
                </button>
              </div>
            </>
          )}
        </section>
      </div>
    </section>
  );
}
