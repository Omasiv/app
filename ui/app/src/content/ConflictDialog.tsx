import { useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { conflictOf, errorText, type Bridge, type DraftRef, type Entry } from "@pressroom/bridge";
import { SkelLines } from "../loading";

export interface ConflictDialogProps {
  bridge: Bridge;
  siteId: string;
  /** The draft whose publish hit a "path" conflict, at the tip the user saw. */
  draft: DraftRef;
  /** "restarted": the draft now sits on the current publish branch (publish it); "discarded": it is gone. */
  onResolved(kind: "restarted" | "discarded", draft?: DraftRef): void;
  onCancel(): void;
}

/** An entry as plain text: one "key: value" line per field, then the body. */
export function entryText(e: Entry): string {
  const keys = [...e.keys, ...Object.keys(e.fields).filter((k) => !e.keys.includes(k))];
  const lines = keys
    .filter((k) => k in e.fields)
    .map((k) => `${k}: ${JSON.stringify(e.fields[k])}`);
  return `${lines.join("\n")}\n\n${e.body}`;
}

/**
 * The entry changed on the publish branch since its draft started. Shows both
 * versions; the user keeps one whole. Nothing is merged (ADR 0002).
 */
export function ConflictDialog({
  bridge,
  siteId,
  draft,
  onResolved,
  onCancel,
}: ConflictDialogProps) {
  const [published, setPublished] = useState<Entry | null>(null);
  const [mine, setMine] = useState<Entry | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const online = useOnline();
  const taxonomy = draft.name.startsWith("_taxonomies/");
  // Bumped to fetch both versions again (the published one moved while the dialog was open).
  const [tick, setTick] = useState(0);

  useEffect(() => {
    if (taxonomy) return;
    let live = true;
    Promise.all([
      bridge.getPublished(siteId, draft.entry),
      bridge.getEntry(siteId, draft.entry),
    ]).then(
      ([p, m]) => {
        if (!live) return;
        setPublished(p);
        setMine(m);
      },
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, draft, tick, taxonomy]);

  const act = async (kind: "restarted" | "discarded") => {
    setBusy(true);
    setError("");
    try {
      if (kind === "restarted") {
        if (!published) {
          setBusy(false);
          return;
        }
        // Leased on the version shown: a newer publish is never replaced unseen.
        onResolved(kind, await bridge.restartDraft(siteId, draft, published.base));
      } else {
        await bridge.discardDraft(siteId, draft);
        onResolved(kind);
      }
    } catch (e) {
      if (conflictOf(e)?.kind === "path") {
        setError("The published version changed again. Here it is; choose again.");
        setPublished(null);
        setTick((n) => n + 1);
      } else setError(explain(e, "Choosing a version"));
      setBusy(false);
    }
  };

  return (
    <div role="alertdialog" aria-labelledby="pr-conflict-title" className="pr-dialog pr-conflict">
      <p id="pr-conflict-title">
        {taxonomy ? (
          "An entry in this taxonomy draft changed on the published site. Discard the draft and run the term edit again."
        ) : (
          <>
            <strong>{draft.entry.path}</strong> changed on the published site after your draft
            started. Keep one version.
          </>
        )}
      </p>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {!taxonomy && (
        <div className="pr-conflict-versions">
          <figure>
            <figcaption>Published version</figcaption>
            <pre aria-label="Published version">
              {published ? (
                entryText(published)
              ) : (
                <SkelLines n={6} label="Loading the published version" />
              )}
            </pre>
          </figure>
          <figure>
            <figcaption>Your draft</figcaption>
            <pre aria-label="Your draft">
              {mine ? entryText(mine) : <SkelLines n={6} label="Loading your draft" />}
            </pre>
          </figure>
        </div>
      )}
      <button type="button" onClick={onCancel} disabled={busy}>
        Cancel
      </button>
      <OfflineNote online={online} needs="Choosing a version" />
      <button type="button" onClick={() => void act("discarded")} disabled={busy || !online}>
        {taxonomy ? "Discard taxonomy draft" : "Use the published version"}
      </button>
      {!taxonomy && (
        <button
          type="button"
          className="pr-primary"
          onClick={() => void act("restarted")}
          disabled={busy || !published || !online}
        >
          Keep my draft
        </button>
      )}
    </div>
  );
}
