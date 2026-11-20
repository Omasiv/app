import { useState } from "react";
import { errorText, type Bridge, type Subscription } from "@pressroom/bridge";

const KIND: Record<string, string> = { feed: "Feed", bluesky: "Bluesky", "standard-site": "Standard.site" };

function Row({ bridge, sub, onChanged, fail }: { bridge: Bridge; sub: Subscription; onChanged(): void; fail(m: string): void }) {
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
      <div className="rd-mfields">
        <label><span className="lib-vh">Name of {sub.title}</span><input value={title} onChange={(e) => setTitle(e.target.value)} aria-label={`Name of ${sub.title}`} /></label>
        <label><span className="lib-vh">Folder of {sub.title}</span><input value={folder} onChange={(e) => setFolder(e.target.value)} placeholder="No folder" aria-label={`Folder of ${sub.title}`} /></label>
        <span className="lib-badge rd-kind">{KIND[sub.kind] ?? sub.kind}</span>
      </div>
      <p className="lib-meta">{sub.url}</p>
      {sub.error && <p className="lib-meta rd-err">Last fetch failed{sub.errorStatus ? ` (${sub.errorStatus})` : ""}: {sub.error}</p>}
      <div className="rd-mbtns">
        <button type="button" className="lib-btn" disabled={busy || !dirty} onClick={() => void run(() => bridge.updateSubscription(sub.id, title.trim(), folder.trim()))} aria-label={`Save ${sub.title}`}>Save</button>
        {confirm ? (
          <>
            <span className="pr-muted">Its posts and read marks leave this device.</span>
            <button type="button" className="lib-btn" onClick={() => setConfirm(false)}>Keep</button>
            <button type="button" className="lib-btn danger-fill" disabled={busy} onClick={() => void run(() => bridge.unsubscribe(sub.id))} aria-label={`Confirm unfollow ${sub.title}`}>Unfollow</button>
          </>
        ) : (
          <button type="button" className="lib-btn" disabled={busy} onClick={() => setConfirm(true)} aria-label={`Unfollow ${sub.title}`}>Unfollow</button>
        )}
      </div>
    </li>
  );
}

/** The subscriptions: rename, move to a folder, unfollow; bring feeds in from, or take them out as, OPML. */
export function ManageFeeds({ bridge, sources, onChanged, onClose }: { bridge: Bridge; sources: Subscription[]; onChanged(): void; onClose(): void }) {
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [paste, setPaste] = useState("");
  const [exported, setExported] = useState<string | null>(null);

  const doImport = async (opml: string) => {
    setError("");
    setMessage("");
    try {
      const n = await bridge.importSubscriptions(opml);
      setMessage(n ? `Added ${n} feed${n > 1 ? "s" : ""}. Refresh to fetch their posts.` : "Nothing new: you already follow these.");
      setPaste("");
      onChanged();
    } catch (e) {
      setError(errorText(e));
    }
  };
  return (
    <section aria-label="Manage feeds" className="lib-panel rd-manage">
      <div className="rd-mhead">
        <h2>Manage feeds</h2>
        <button type="button" className="lib-btn" onClick={onClose}>Done</button>
      </div>
      {error && <p role="alert" className="pr-error">{error}</p>}
      {message && <p role="status" className="lib-msg ok">{message}</p>}
      <ul className="rd-mlist" aria-label="Subscriptions">
        {sources.map((s) => <Row key={`${s.id}:${s.title}:${s.folder}`} bridge={bridge} sub={s} onChanged={onChanged} fail={setError} />)}
      </ul>
      <div className="rd-opml">
        <h3>OPML</h3>
        <p className="pr-muted">Move subscriptions to or from any other feed reader.</p>
        <label className="lib-btn rd-file">
          Import a file…
          <input type="file" accept=".opml,.xml,text/xml" className="lib-vh" aria-label="OPML file" onChange={(e) => { const f = e.target.files?.[0]; if (f) void f.text().then(doImport); e.target.value = ""; }} />
        </label>
        <textarea value={paste} onChange={(e) => setPaste(e.target.value)} placeholder="…or paste OPML here" aria-label="Paste OPML" rows={3} />
        <div className="rd-mbtns">
          <button type="button" className="lib-btn" disabled={!paste.trim()} onClick={() => void doImport(paste)}>Import pasted OPML</button>
          <button type="button" className="lib-btn" onClick={() => void bridge.exportSubscriptions().then(setExported, (e) => setError(errorText(e)))}>Export…</button>
        </div>
        {exported !== null && <textarea readOnly value={exported} aria-label="Exported OPML" rows={6} onFocus={(e) => e.currentTarget.select()} />}
      </div>
    </section>
  );
}
