import { Button, Dialog, Notice, Select, TextField } from "@pressroom/components";
import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type Collection,
  type DraftRef,
  type Entry,
} from "@pressroom/bridge";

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
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setOp("")}
          title={
            op === "delete"
              ? "Delete this entry?"
              : op === "move"
                ? "Rename or move this entry"
                : "Duplicate this entry"
          }
          description={
            op === "delete"
              ? `It's removed from the site when you publish the draft this starts${entry.ref.path.endsWith("/index.md") ? ", with every file in its folder" : ""}.`
              : op === "move"
                ? "The move is a draft: it happens when you publish it. Links to the old address on your site aren't changed."
                : "Copy this entry into a new draft."
          }
          actions={
            <>
              <Button onPress={() => setOp("")}>Cancel</Button>
              <Button
                variant={op === "delete" ? "danger" : "primary"}
                disabled={busy || (op !== "delete" && !slug.trim())}
                onPress={() => void go()}
              >
                {op === "delete" ? "Delete entry" : op === "move" ? "Move" : "Duplicate"}
              </Button>
            </>
          }
        >
          {op !== "delete" && (
            <TextField
              label="New slug"
              value={slug}
              onChange={setSlug}
              input={{ spellCheck: false, autoFocus: true }}
            />
          )}
          {op === "move" && collections.length > 1 && (
            <Select
              label="Collection"
              value={into}
              onChange={setInto}
              options={collections.map((c) => ({ value: c.name, label: c.label || c.name }))}
            />
          )}
          {error && <Notice kind="error">{error}</Notice>}
        </Dialog>
      )}
    </>
  );
}
