import { useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type FeedCandidate, type Subscription } from "@pressroom/bridge";
import { FeedTile } from "./FeedTile";
import { Icon } from "./icons";
import { Spinner } from "../loading";

const KIND: Record<string, string> = {
  feed: "Feed",
  bluesky: "Bluesky",
  "standard-site": "Standard.site",
};

type Guess = "" | "site" | "feed" | "bluesky" | "none";
const GUESS: Record<Exclude<Guess, "">, string> = {
  site: "Website",
  feed: "Feed",
  bluesky: "Bluesky",
  none: "Not an address",
};
/** What the typed text looks like, before anything is fetched. */
function guess(text: string): Guess {
  const v = text.trim();
  if (!v) return "";
  if (
    /^@?[\w-]+(\.[\w-]+)*\.bsky\.social$/i.test(v) ||
    /^did:(plc|web):/i.test(v) ||
    /^@[\w.-]+\.[a-z]{2,}$/i.test(v)
  )
    return "bluesky";
  if (!/^(https?:\/\/)?[\w-]+(\.[\w-]+)+(:\d+)?(\/\S*)?$/i.test(v)) return "none";
  if (/(\.(xml|rss|atom)|\/(feed|rss|atom)(\.\w+)?\/?)$/i.test(v) || /[?&]feed=/i.test(v))
    return "feed";
  return "site";
}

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
  onExplore,
}: {
  bridge: Bridge;
  folders: string[];
  first?: boolean;
  onAdded(s: Subscription): void;
  onCancel?(): void;
  /** Opens Explore, for when you don't know what to follow. */
  onExplore?(): void;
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
  // Most feeds are added by copying a site's address: start with the clipboard's, selected.
  const inputRef = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (first) return;
    let live = true;
    navigator.clipboard
      ?.readText?.()
      .then((t) => {
        const v = t.trim();
        if (!live || !v || v.length > 300 || /\s/.test(v) || guess(v) === "none") return;
        setInput((cur) => cur || v);
        requestAnimationFrame(() => inputRef.current?.select());
      })
      .catch(() => {});
    return () => {
      live = false;
    };
  }, [first]);

  const look = async () => {
    setBusy(true);
    setError("");
    try {
      const cs = await bridge.discoverFeeds(input.trim());
      // The first-run form follows a single match at once; the dialog shows it first.
      if (cs.length === 1 && first) await follow(cs[0]!, true);
      else if (cs.length === 0) setError("No feed found at that address.");
      else setFound(cs);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!input.trim() || busy) return;
    if (!first && found?.length === 1 && !followed.has(found[0]!.url)) void follow(found[0]!, true);
    else void look();
  };
  const kind = first ? "" : guess(input);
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
        ref={inputRef}
        placeholder={
          first ? "Site, feed, or Bluesky handle" : "example.com, a feed URL, or @name.bsky.social"
        }
        spellCheck={false}
        autoFocus={!first}
        aria-invalid={!!error}
      />
      {kind && (
        <span className={`rd-guess ${kind}`} aria-live="polite">
          {GUESS[kind]}
        </span>
      )}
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
                <Spinner />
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
        <FolderPick folders={folders} value={folder} onChange={setFolder} />
      </div>
      {status}
      {found && (
        <FoundList
          found={found}
          followed={followed}
          busy={busy}
          onFollow={(c) => void follow(c, found.length === 1)}
        />
      )}
      <div className="rd-addfoot">
        {onExplore && (
          <span className="rd-explore">
            Not sure what to follow?{" "}
            <button type="button" className="rd-linkbtn" onClick={onExplore}>
              Browse Explore
            </button>
          </span>
        )}
        {onCancel && (
          <button type="button" className="ctl-btn" onClick={onCancel}>
            Cancel
          </button>
        )}
        <button type="submit" className="ctl-cta" disabled={busy || !input.trim()}>
          {busy ? (
            <>
              <Spinner />
              Looking…
            </>
          ) : found?.length === 1 ? (
            <>
              Follow <kbd>↵</kbd>
            </>
          ) : (
            <>
              Find feed <kbd>↵</kbd>
            </>
          )}
        </button>
      </div>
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

/** Where a new feed goes: no folder, one you already have, or a new one you name. */
function FolderPick({
  folders,
  value,
  onChange,
}: {
  folders: string[];
  value: string;
  onChange(v: string): void;
}) {
  const [naming, setNaming] = useState(false);
  const isNew = naming || (value !== "" && !folders.includes(value));
  return (
    <div className="rd-folderpick" role="radiogroup" aria-label="Folder">
      <span className="rd-fp-lab">
        <Icon name="folder" /> Folder
      </span>
      {[{ id: "", label: "None" }, ...folders.map((f) => ({ id: f, label: f }))].map((o) => (
        <button
          key={o.id || "none"}
          type="button"
          role="radio"
          aria-checked={!isNew && value === o.id}
          className={`rd-fp${!isNew && value === o.id ? " on" : ""}`}
          onClick={() => {
            setNaming(false);
            onChange(o.id);
          }}
        >
          {o.label}
        </button>
      ))}
      {isNew ? (
        <span className="rd-fp-newwrap">
          <input
            className="rd-fp-new"
            aria-label="New folder name"
            placeholder="New folder name"
            autoFocus={naming}
            value={value}
            onChange={(e) => onChange(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape") {
                e.preventDefault();
                e.stopPropagation(); // close the name box, not the dialog
                setNaming(false);
                onChange("");
              }
            }}
            onBlur={() => !value.trim() && setNaming(false)}
          />
          <button
            type="button"
            className="rd-fp-x"
            aria-label="Cancel new folder"
            onClick={() => {
              setNaming(false);
              onChange("");
            }}
          >
            <Icon name="close" />
          </button>
        </span>
      ) : (
        <button
          type="button"
          role="radio"
          aria-checked={false}
          className="rd-fp add"
          onClick={() => {
            setNaming(true);
            onChange("");
          }}
        >
          <Icon name="plus" /> New folder
        </button>
      )}
    </div>
  );
}
