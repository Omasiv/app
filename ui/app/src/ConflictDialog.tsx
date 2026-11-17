import { useEffect, useState } from "react";
import { errorText, type Bridge, type DraftRef, type Entry } from "@pressroom/bridge";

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
  const lines = keys.filter((k) => k in e.fields).map((k) => `${k}: ${JSON.stringify(e.fields[k])}`);
  return `${lines.join("\n")}\n\n${e.body}`;
}

/**
 * The entry changed on the publish branch since its draft started. Shows both
 * versions; the user keeps one whole. Nothing is merged (ADR 0002).
 */
export function ConflictDialog({ bridge, siteId, draft, onResolved, onCancel }: ConflictDialogProps) {
  const [published, setPublished] = useState<Entry | null>(null);
  const [mine, setMine] = useState<Entry | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let live = true;
    Promise.all([bridge.getPublished(siteId, draft.entry), bridge.getEntry(siteId, draft.entry)]).then(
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
  }, [bridge, siteId, draft]);

  const act = async (kind: "restarted" | "discarded") => {
    setBusy(true);
    setError("");
    try {
      if (kind === "restarted") onResolved(kind, await bridge.restartDraft(siteId, draft));
      else {
        await bridge.discardDraft(siteId, draft);
        onResolved(kind);
      }
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };

  return (
    <div role="alertdialog" aria-labelledby="pr-conflict-title" className="pr-dialog pr-conflict">
      <p id="pr-conflict-title"><strong>{draft.entry.path}</strong> changed on the published site after your draft started. Keep one version.</p>
      {error && <p role="alert" className="pr-error">{error}</p>}
      <div className="pr-conflict-versions">
        <figure>
          <figcaption>Published version</figcaption>
          <pre aria-label="Published version">{published ? entryText(published) : "Loading…"}</pre>
        </figure>
        <figure>
          <figcaption>Your draft</figcaption>
          <pre aria-label="Your draft">{mine ? entryText(mine) : "Loading…"}</pre>
        </figure>
      </div>
      <button type="button" onClick={onCancel} disabled={busy}>Cancel</button>
      <button type="button" onClick={() => void act("discarded")} disabled={busy}>Use the published version</button>
      <button type="button" className="pr-primary" onClick={() => void act("restarted")} disabled={busy}>Keep my draft</button>
    </div>
  );
}
