import { useState } from "react";
import { errorText, type Bridge, type FeedCandidate, type Subscription } from "@pressroom/bridge";
import { FeedTile } from "./FeedTile";
import { Icon } from "./icons";

const KIND: Record<string, string> = {
  feed: "Feed",
  bluesky: "Bluesky",
  "standard-site": "Standard.site",
};

/**
 * Follow something: an address, a site, a Bluesky handle. One match is followed at once; several
 * are listed to pick from. `first` is the compact form inside the first-run screen.
 */
export function AddFeed({
  bridge,
  folders,
  first,
  onAdded,
  onCancel,
}: {
  bridge: Bridge;
  folders: string[];
  first?: boolean;
  onAdded(s: Subscription): void;
  onCancel?(): void;
}) {
  const [input, setInput] = useState("");
  const [found, setFound] = useState<FeedCandidate[] | null>(null);
  const [followed, setFollowed] = useState<Set<string>>(new Set());
  const [folder, setFolder] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const follow = async (c: FeedCandidate, single: boolean) => {
    setBusy(true);
    setError("");
    try {
      const s = await bridge.subscribe({
        kind: c.kind,
        url: c.url,
        title: c.title,
        folder: folder.trim(),
      });
      if (single) onAdded(s);
      else {
        setFollowed((f) => new Set(f).add(c.url));
        onAdded(s);
      }
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const look = async () => {
    setBusy(true);
    setError("");
    try {
      const cs = await bridge.discoverFeeds(input.trim());
      if (cs.length === 1) await follow(cs[0]!, true);
      else setFound(cs);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (input.trim() && !busy) void look();
  };
  const field = (
    <label className={`ctl-field u${error ? " err" : ""}`}>
      <Icon name="link" />
      <span className="lib-vh">Feed address</span>
      <input
        value={input}
        onChange={(e) => {
          setInput(e.target.value);
          setFound(null);
          setError("");
        }}
        placeholder="Site, feed, or Bluesky handle"
        spellCheck={false}
        autoFocus={!first}
        aria-invalid={!!error}
      />
    </label>
  );
  const status = (
    <>
      {busy && !found && (
        <p role="status" className="ctl-msg info">
          Checking {input.trim() || "that address"} for feeds, Bluesky and Standard.site records…
        </p>
      )}
      {error && (
        <p role="alert" className="ctl-msg err">
          <Icon name="warn" />
          {error}
        </p>
      )}
    </>
  );

  if (first) {
    return (
      <>
        <form className="rd-first" noValidate onSubmit={submit} aria-label="Follow a feed">
          {field}
          <button type="submit" className="ctl-cta" disabled={busy || !input.trim()}>
            {busy ? (
              <>
                <span className="ctl-spin" />
                Looking…
              </>
            ) : (
              "Follow"
            )}
          </button>
        </form>
        {status}
        {found && (
          <FoundList
            found={found}
            followed={followed}
            busy={busy}
            onFollow={(c) => void follow(c, false)}
          />
        )}
      </>
    );
  }

  return (
    <form className="ctl-panel rd-addbar" noValidate aria-label="Add a feed" onSubmit={submit}>
      <div className="rd-addrow">
        {field}
        <label className="ctl-field f">
          <Icon name="folder" />
          <span className="lib-vh">Folder (optional)</span>
          <input
            value={folder}
            onChange={(e) => setFolder(e.target.value)}
            list="rd-folders"
            placeholder="Folder (optional)"
          />
          <datalist id="rd-folders">
            {folders.map((f) => (
              <option key={f} value={f} />
            ))}
          </datalist>
        </label>
        <button type="submit" className="ctl-cta" disabled={busy || !input.trim()}>
          {busy ? (
            <>
              <span className="ctl-spin" />
              Looking…
            </>
          ) : (
            <>
              Find feed <kbd>↵</kbd>
            </>
          )}
        </button>
        {onCancel && (
          <button type="button" className="ctl-btn icon" aria-label="Close" onClick={onCancel}>
            <Icon name="close" />
          </button>
        )}
      </div>
      {status}
      {found && (
        <FoundList
          found={found}
          followed={followed}
          busy={busy}
          onFollow={(c) => void follow(c, false)}
        />
      )}
    </form>
  );
}

function FoundList({
  found,
  followed,
  busy,
  onFollow,
}: {
  found: FeedCandidate[];
  followed: Set<string>;
  busy: boolean;
  onFollow(c: FeedCandidate): void;
}) {
  return (
    <ul className="rd-found" aria-label={`${found.length} feeds found`}>
      <li className="ctl-msg info">{found.length} found</li>
      {found.map((c) => (
        <li key={c.url} className="rd-frow">
          <FeedTile title={c.title || c.url} />
          <div className="grow">
            <b>{c.title || c.url}</b>
            <span className="rd-u2 ctl-mono">{c.url}</span>
          </div>
          <span className={`ctl-kind ${c.kind}`}>{KIND[c.kind] ?? c.kind}</span>
          {followed.has(c.url) ? (
            <span className="ctl-msg ok">
              <Icon name="check" />
              Following
            </span>
          ) : (
            <button
              type="button"
              className="ctl-btn sm"
              disabled={busy}
              onClick={() => onFollow(c)}
              aria-label={`Follow ${c.title || c.url}`}
            >
              Follow
            </button>
          )}
        </li>
      ))}
    </ul>
  );
}
