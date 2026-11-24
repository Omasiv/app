import { useEffect, useState } from "react";
import { explain } from "../sync/offline";
import { type Bridge, type Entry, type EntryCommit } from "@pressroom/bridge";
import { Busy, SkelRows } from "../loading";

/** The entry's changes on the publish branch; view one and restore it as a draft. */
export function EntryHistory({
  bridge,
  siteId,
  entry,
  onRestored,
  onClose,
}: {
  bridge: Bridge;
  siteId: string;
  entry: Entry;
  onRestored(): void;
  onClose?(): void;
}) {
  const [commits, setCommits] = useState<EntryCommit[] | null>(null);
  const [more, setMore] = useState(false);
  const [viewing, setViewing] = useState<{ commit: EntryCommit; entry: Entry } | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    void bridge.entryHistory(siteId, entry.ref).then(
      (h) => {
        setCommits(h.commits);
        setMore(h.more);
      },
      (e) => setError(explain(e, "Viewing the history")),
    );
  }, [bridge, siteId, entry.ref]);

  const open = async (c: EntryCommit) => {
    setError("");
    try {
      setViewing({ commit: c, entry: await bridge.getEntryAt(siteId, entry.ref, c.rev) });
    } catch (e) {
      setError(explain(e, "Opening an older version"));
    }
  };
  const restore = async () => {
    if (!viewing) return;
    setBusy(true);
    setError("");
    try {
      await bridge.restoreEntry(siteId, entry.ref, viewing.commit.rev, entry.base);
      onRestored();
    } catch (e) {
      setError(explain(e, "Restoring an older version"));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="pr-card pr-history" aria-label="History">
      <h3>
        History
        {onClose && (
          <>
            {" "}
            <button type="button" className="pr-link" onClick={onClose}>
              Close
            </button>
          </>
        )}
      </h3>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {!commits && !error && <SkelRows n={4} label="Loading the history" />}
      {commits?.length === 0 && <p>No published changes yet.</p>}
      {commits && commits.length > 0 && (
        <ol className="pr-history-list">
          {commits.map((c, i) => (
            <li key={c.rev}>
              <button
                type="button"
                className="pr-link"
                aria-current={viewing?.commit.rev === c.rev}
                onClick={() => void open(c)}
              >
                {new Date(c.when).toLocaleString()}
              </button>{" "}
              <span>{c.message.split("\n")[0]}</span>{" "}
              <span className="pr-muted">
                {c.login ? `@${c.login}` : c.author}
                {i === 0 ? " · current" : ""}
              </span>
            </li>
          ))}
        </ol>
      )}
      {more && <p className="pr-muted">Older changes aren't shown.</p>}
      {viewing && (
        <div aria-label="Old version" role="group">
          <h4>As of {new Date(viewing.commit.when).toLocaleString()}</h4>
          <pre className="pr-history-fields">{JSON.stringify(viewing.entry.fields, null, 2)}</pre>
          <pre className="pr-history-body">{viewing.entry.body}</pre>
          <button
            type="button"
            className="pr-primary"
            disabled={busy || entry.readOnly}
            onClick={() => void restore()}
          >
            <Busy busy={!!busy} busyLabel="Restoring…" label="Restore this version as a draft" />
          </button>
        </div>
      )}
    </section>
  );
}
