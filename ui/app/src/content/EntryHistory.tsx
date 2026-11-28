import {
  Badge,
  Button,
  Dialog,
  Disclosure,
  Notice,
  RowButton,
  Segmented,
} from "@pressroom/components";
import { Preview } from "@pressroom/editor";
import { useEffect, useState } from "react";
import { explain } from "../sync/offline";
import { type Bridge, type Entry, type EntryCommit } from "@pressroom/bridge";
import { Busy, SkelRows } from "../loading";
import { hunks, lineDiff } from "./lineDiff";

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
  const [viewing, setViewing] = useState<{ commit: EntryCommit; entry: Entry | null } | null>(null);
  const [mode, setMode] = useState<"version" | "changes">("version");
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
    // The dialog opens at once with a loading state, so the click is answered while the old
    // version is read.
    setMode("version");
    setViewing({ commit: c, entry: null });
    try {
      const old = await bridge.getEntryAt(siteId, entry.ref, c.rev);
      setViewing((v) => (v?.commit.rev === c.rev ? { commit: c, entry: old } : v));
    } catch (e) {
      setViewing(null);
      setError(explain(e, "Opening an older version"));
    }
  };
  const restore = async () => {
    if (!viewing?.entry) return;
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

  const old = viewing?.entry ?? null;
  const day = (iso: string) =>
    new Date(iso).toLocaleDateString(undefined, {
      day: "numeric",
      month: "short",
      year: "numeric",
    });
  const time = (iso: string) =>
    new Date(iso).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });

  return (
    <section className="pr-history" aria-label="History">
      <h3>
        History
        {onClose && (
          <>
            {" "}
            <Button variant="link" onPress={onClose}>
              Close
            </Button>
          </>
        )}
      </h3>
      {error && <Notice kind="error">{error}</Notice>}
      {!commits && !error && <SkelRows n={4} label="Loading the history" />}
      {commits?.length === 0 && <p className="pr-muted">No published changes yet.</p>}
      {commits && commits.length > 0 && (
        <ol className="hs-list">
          {commits.map((c, i) => (
            <li key={c.rev} className="hs-item">
              <RowButton
                align="top"
                selected={viewing?.commit.rev === c.rev}
                busy={viewing?.commit.rev === c.rev && !viewing.entry}
                title={new Date(c.when).toLocaleString()}
                onPress={() => void open(c)}
              >
                <span
                  className={`hs-dot${viewing?.commit.rev === c.rev ? " on" : ""}`}
                  aria-hidden="true"
                />
                <span className="hs-main">
                  <span className="hs-msg">{c.message.split("\n")[0]}</span>
                  <span className="hs-meta">
                    {day(c.when)} · {time(c.when)} · {c.login ? `@${c.login}` : c.author}
                  </span>
                </span>
                {i === 0 && <Badge state="neutral">Current</Badge>}
              </RowButton>
            </li>
          ))}
        </ol>
      )}
      {more && <p className="pr-muted">Older changes aren't shown.</p>}
      {viewing && (
        <Dialog
          open
          size="full"
          titleHidden
          title={`Version of ${day(viewing.commit.when)}`}
          onOpenChange={(o) => !o && !busy && setViewing(null)}
        >
          <div className="hs-dialog">
            <header className="hs-head">
              <div className="hs-head-text">
                <h2>
                  {day(viewing.commit.when)}, {time(viewing.commit.when)}
                </h2>
                <p>
                  {viewing.commit.message.split("\n")[0]}
                  <span>
                    {" "}
                    · {viewing.commit.login ? `@${viewing.commit.login}` : viewing.commit.author}
                  </span>
                </p>
              </div>
              <Segmented
                compact
                label="View"
                value={mode}
                onChange={setMode}
                options={[
                  { value: "version", label: "This version" },
                  { value: "changes", label: "Changes since" },
                ]}
              />
            </header>
            <div className="hs-scroll">
              <div className="hs-col" aria-label="Old version" role="group" aria-busy={!old}>
                {!old ? (
                  <SkelRows n={6} label="Loading this version" />
                ) : mode === "version" ? (
                  <>
                    {Object.keys(old.fields).length > 0 && (
                      <div className="hs-details">
                        <Disclosure summary={`Fields (${Object.keys(old.fields).length})`}>
                          <dl className="hs-fields">
                            {Object.entries(old.fields).map(([k, v]) => (
                              <div key={k}>
                                <dt>{k}</dt>
                                <dd>{show(v)}</dd>
                              </div>
                            ))}
                          </dl>
                        </Disclosure>
                      </div>
                    )}
                    <Preview source={old.body} />
                  </>
                ) : (
                  <Changes old={old} now={entry} />
                )}
              </div>
            </div>
            <footer className="hs-foot">
              <Button disabled={!!busy} onPress={() => setViewing(null)}>
                Close
              </Button>
              <Button
                variant="primary"
                disabled={!!busy || !old || entry.readOnly}
                onPress={() => void restore()}
              >
                <Busy busy={!!busy} busyLabel="Restoring…" label="Restore as a draft" />
              </Button>
            </footer>
          </div>
        </Dialog>
      )}
    </section>
  );
}

/** A field value as a person would write it: lists joined, objects as key: value. */
function show(v: unknown): string {
  if (v === null || v === undefined) return "";
  if (typeof v === "string") return v;
  if (Array.isArray(v)) return v.map(show).join(", ");
  if (typeof v === "object")
    return Object.entries(v as Record<string, unknown>)
      .map(([k, x]) => `${k}: ${show(x)}`)
      .join("; ");
  return String(v);
}

/** What changed between an older version and the entry as it is now (old to now). */
function Changes({ old, now }: { old: Entry; now: Entry }) {
  const keys = [...new Set([...Object.keys(old.fields), ...Object.keys(now.fields)])];
  const fields = keys.filter((k) => show(old.fields[k]) !== show(now.fields[k]));
  const body = hunks(lineDiff(old.body, now.body));
  const bodyChanged = body.some(
    (h) => h.kind === "lines" && h.lines.some((l) => l.kind !== "same"),
  );
  if (fields.length === 0 && !bodyChanged)
    return <p className="pr-muted">This version is the same as the entry now.</p>;
  return (
    <div className="hs-diff">
      {fields.length > 0 && (
        <div className="hs-diff-block" aria-label="Field changes">
          {fields.map((k) => (
            <div key={k} className="hs-diff-field">
              <span className="hs-diff-key">{k}</span>
              {old.fields[k] !== undefined && <del>{show(old.fields[k])}</del>}
              {now.fields[k] !== undefined && <ins>{show(now.fields[k])}</ins>}
            </div>
          ))}
        </div>
      )}
      {bodyChanged && (
        <div className="hs-diff-block" aria-label="Text changes">
          {body.map((h, i) =>
            h.kind === "gap" ? (
              <div key={i} className="hs-diff-gap">
                {h.count} unchanged {h.count === 1 ? "line" : "lines"}
              </div>
            ) : (
              h.lines.map((l, j) => (
                <div key={`${i}:${j}`} className={`hs-diff-line ${l.kind}`}>
                  <span className="hs-diff-mark" aria-hidden="true">
                    {l.kind === "add" ? "+" : l.kind === "del" ? "−" : ""}
                  </span>
                  <span>{l.text || " "}</span>
                </div>
              ))
            ),
          )}
        </div>
      )}
    </div>
  );
}
