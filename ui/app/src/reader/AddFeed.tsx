import { useState } from "react";
import { errorText, type Bridge, type FeedCandidate, type Subscription } from "@pressroom/bridge";

const KIND: Record<string, string> = { feed: "Feed", bluesky: "Bluesky", "standard-site": "Standard.site" };

/** Follow something: an address, a site, a Bluesky handle. Shows what was found, then follows the one you pick. */
export function AddFeed({ bridge, folders, onAdded, onCancel }: { bridge: Bridge; folders: string[]; onAdded(s: Subscription): void; onCancel?(): void }) {
  const [input, setInput] = useState("");
  const [found, setFound] = useState<FeedCandidate[] | null>(null);
  const [folder, setFolder] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const follow = async (c: FeedCandidate) => {
    setBusy(true);
    setError("");
    try {
      onAdded(await bridge.subscribe({ kind: c.kind, url: c.url, title: c.title, folder: folder.trim() }));
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  const look = async () => {
    setBusy(true);
    setError("");
    try {
      const cs = await bridge.discoverFeeds(input.trim());
      if (cs.length === 1) await follow(cs[0]!);
      else {
        setFound(cs);
        setBusy(false);
      }
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };

  return (
    <form className="lib-save rd-add" noValidate onSubmit={(e) => { e.preventDefault(); if (input.trim() && !busy) void look(); }}>
      <label className="lib-fld lib-url">
        <span className="lib-vh">Feed address</span>
        <input value={input} onChange={(e) => { setInput(e.target.value); setFound(null); setError(""); }} placeholder="A site, a feed address or @name.bsky.social" spellCheck={false} />
      </label>
      <label className="lib-fld lib-note">
        <span className="lib-vh">Folder (optional)</span>
        <input value={folder} onChange={(e) => setFolder(e.target.value)} list="rd-folders" placeholder="Folder (optional)" />
        <datalist id="rd-folders">{folders.map((f) => <option key={f} value={f} />)}</datalist>
      </label>
      <button type="submit" className="lib-savebtn" disabled={busy || !input.trim()}>{busy ? "Looking…" : "Find feed"}</button>
      {onCancel && <button type="button" className="lib-btn" onClick={onCancel}>Cancel</button>}
      {error && <p role="alert" className="lib-msg err">{error}</p>}
      {found && (
        <ul className="rd-found" aria-label="Feeds found">
          {found.map((c) => (
            <li key={c.url}>
              <span><b>{c.title || c.url}</b> <span className="lib-badge rd-kind">{KIND[c.kind] ?? c.kind}</span><span className="lib-meta">{c.url}</span></span>
              <button type="button" className="lib-btn" disabled={busy} onClick={() => void follow(c)} aria-label={`Follow ${c.title || c.url}`}>Follow</button>
            </li>
          ))}
        </ul>
      )}
    </form>
  );
}
