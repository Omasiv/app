import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type Collection,
  type DraftRef,
  type Entry,
} from "@pressroom/bridge";

export type EntryOp = "" | "duplicate" | "move" | "delete";
type Op = "" | "duplicate" | "move" | "delete";

/** Duplicate, rename or move, and delete: each starts a draft. */
export function EntryOps({
  bridge,
  siteId,
  entry,
  collections,
  request,
  onDone,
}: {
  bridge: Bridge;
  siteId: string;
  entry: Entry;
  collections: Collection[];
  /** Asks for an operation: the page's menu picks one; n changes on every pick. */
  request?: { op: Exclude<Op, "">; n: number };
  /** A draft was started; open its entry. */
  onDone(d: DraftRef, op: Exclude<Op, "">): void;
}) {
  const [op, setOp] = useState<Op>("");
  const [slug, setSlug] = useState("");
  const [into, setInto] = useState(entry.ref.collection);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const start = (o: Op) => {
    setOp(o);
    setError("");
    setSlug(o === "duplicate" ? `${entry.slug}-copy` : entry.slug);
    setInto(entry.ref.collection);
  };
  useEffect(() => {
    if (request) start(request.op);
  }, [request?.n]); // eslint-disable-line react-hooks/exhaustive-deps
  const go = async () => {
    if (!op) return;
    setBusy(true);
    setError("");
    try {
      const d =
        op === "delete"
          ? await bridge.deleteEntry(siteId, entry.ref, entry.base)
          : op === "move"
            ? await bridge.renameEntry(siteId, entry.ref, entry.base, { collection: into, slug })
            : await bridge.duplicateEntry(siteId, entry.ref, slug);
      setOp("");
      onDone(d, op);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      {op && (
        <div role="alertdialog" aria-labelledby="pr-op-title" className="pr-dialog">
          {op === "delete" ? (
            <p id="pr-op-title">
              Delete this entry? It's removed from the site when you publish the draft this starts
              {entry.ref.path.endsWith("/index.md") ? ", with every file in its folder" : ""}.
            </p>
          ) : (
            <>
              <p id="pr-op-title">
                {op === "move"
                  ? "Rename or move this entry. The move is a draft: it happens when you publish it."
                  : "Copy this entry into a new draft."}
              </p>
              <label>
                New slug{" "}
                <input
                  value={slug}
                  onChange={(e) => setSlug(e.target.value)}
                  spellCheck={false}
                  autoFocus
                />
              </label>
              {op === "move" && collections.length > 1 && (
                <label>
                  Collection{" "}
                  <select value={into} onChange={(e) => setInto(e.target.value)}>
                    {collections.map((c) => (
                      <option key={c.name} value={c.name}>
                        {c.label || c.name}
                      </option>
                    ))}
                  </select>
                </label>
              )}
              {op === "move" && (
                <p className="pr-muted">Links to the old address on your site aren't changed.</p>
              )}
            </>
          )}
          {error && (
            <p role="alert" className="pr-error">
              {error}
            </p>
          )}
          <button type="button" onClick={() => setOp("")}>
            Cancel
          </button>
          <button
            type="button"
            className={op === "delete" ? "pr-danger" : "pr-primary"}
            disabled={busy || (op !== "delete" && !slug.trim())}
            onClick={() => void go()}
          >
            {op === "delete" ? "Delete entry" : op === "move" ? "Move" : "Duplicate"}
          </button>
        </div>
      )}
    </>
  );
}
