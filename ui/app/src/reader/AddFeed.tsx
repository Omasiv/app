import { Badge, Button, Kbd, Notice, Select, TextField } from "@pressroom/components";
import { useState } from "react";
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
  const [limit, setLimit] = useState("20");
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
        limit: Number(limit),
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
        <Notice kind="info">
          Checking {input.trim() || "that address"} for feeds, Bluesky and Standard.site records…
        </Notice>
      )}
      {error && <Notice kind="error">{error}</Notice>}
    </>
  );

  if (first) {
    return (
      <>
        <form className="rd-first" noValidate onSubmit={submit} aria-label="Follow a feed">
          {field}
          <Button
            type="submit"
            variant="primary"
            icon={busy ? <Spinner /> : undefined}
            disabled={busy || !input.trim()}
          >
            {busy ? "Looking…" : "Follow"}
          </Button>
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
    <form className="rd-addbar" noValidate aria-label="Add a feed" onSubmit={submit}>
      <div className="rd-addrow">
        <span className="rd-addlab">Address</span>
        {field}
      </div>
      <FolderPick folders={folders} value={folder} onChange={setFolder} />
      <div className="rd-folderpick">
        <span className="rd-addlab">Start with</span>
        <div className="rd-fp-controls">
          <Select bare label="Start with" value={limit} onChange={setLimit} options={FIRST_POSTS} />
        </div>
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
            <Button variant="link" onPress={onExplore}>
              Browse Explore
            </Button>
          </span>
        )}
        {onCancel && <Button onPress={onCancel}>Cancel</Button>}
        <Button
          type="submit"
          variant="primary"
          icon={busy ? <Spinner /> : undefined}
          disabled={busy || !input.trim()}
        >
          {busy ? (
            "Looking…"
          ) : (
            <>
              {found?.length === 1 ? "Follow" : "Find feed"} <Kbd>↵</Kbd>
            </>
          )}
        </Button>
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
            <span className="rd-ftitle">
              <b>{c.title || c.url}</b>
              <Badge state="neutral">{KIND[c.kind] ?? c.kind}</Badge>
            </span>
            <span className="rd-u2 ctl-mono">{c.url}</span>
          </div>
          {followed.has(c.url) ? (
            <Badge state="published">Following</Badge>
          ) : found.length === 1 ? null : (
            <Button
              size="small"
              disabled={busy}
              aria-label={`Follow ${c.title || c.url}`}
              onPress={() => onFollow(c)}
            >
              Follow
            </Button>
          )}
        </li>
      ))}
    </ul>
  );
}

const NEW = "\u0000new";

const FIRST_POSTS = [
  { value: "10", label: "Latest 10 posts" },
  { value: "20", label: "Latest 20 posts" },
  { value: "50", label: "Latest 50 posts" },
  { value: "100", label: "Latest 100 posts" },
  { value: "1000", label: "All posts" },
];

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
  const picked = naming ? NEW : value;
  return (
    <div className="rd-folderpick">
      <span className="rd-addlab">Folder</span>
      <div className="rd-fp-controls">
        <Select
          bare
          label="Folder"
          value={picked}
          onChange={(v) => {
            if (v === NEW) {
              setNaming(true);
              onChange("");
            } else {
              setNaming(false);
              onChange(v);
            }
          }}
          options={[
            { value: "", label: "No folder" },
            ...folders.map((f) => ({ value: f, label: f })),
            { value: NEW, label: "New folder…" },
          ]}
        />
        {naming && (
          <TextField
            label="New folder name"
            hideLabel
            value={value}
            placeholder="Name the folder"
            onChange={onChange}
            input={{
              autoFocus: true,
              onKeyDown: (e) => {
                if (e.key === "Escape") {
                  e.preventDefault();
                  e.stopPropagation(); // close the name box, not the dialog
                  setNaming(false);
                  onChange("");
                }
              },
            }}
          />
        )}
      </div>
    </div>
  );
}
