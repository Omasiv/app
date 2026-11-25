import { useState } from "react";
import { Button, Dialog, Select } from "@pressroom/components";
import type { Bridge, Collection, EntrySummary } from "@pressroom/bridge";
import { runBulk, type BulkAction, type BulkOutcome } from "./bulk";
import { Spinner } from "../../loading";

export type BulkKind = "tag" | "set" | "move" | "delete" | "crossskip";

export interface BulkFlowProps {
  kind: BulkKind;
  rows: EntrySummary[];
  collection: Collection;
  collections: Collection[];
  bridge: Bridge;
  siteId: string;
  /** The cross-post destinations a skip can name (id and name). */
  crossDests?: Array<{ id: string; name: string }>;
  /** Closed. After a run: the paths of the entries that failed (they stay selected); after Cancel: nothing, the selection is kept. */
  onClose(failed?: string[]): void;
}

const plural = (n: number) => `${n} ${n === 1 ? "entry" : "entries"}`;
const SCALARS = ["string", "select", "boolean", "number", "date", "datetime"];
const WORD = { done: "Done", skipped: "Skipped", failed: "Failed" } as const;

/** The form (or confirmation) for a bulk action, its progress, and what happened to each entry. */
export function BulkFlow({
  kind,
  rows,
  collection,
  collections,
  bridge,
  siteId,
  crossDests = [],
  onClose,
}: BulkFlowProps) {
  const lists = collection.fields.filter((f) => f.type === "list");
  const scalars = collection.fields.filter((f) => SCALARS.includes(f.type));
  const [field, setField] = useState(kind === "tag" && lists.length === 1 ? lists[0].name : "");
  const [value, setValue] = useState("");
  const [target, setTarget] = useState("");
  const [dest, setDest] = useState(crossDests.length === 1 ? crossDests[0].id : "");
  const [skip, setSkip] = useState(true);
  const [progress, setProgress] = useState<[number, number] | null>(null);
  const [outcomes, setOutcomes] = useState<BulkOutcome[] | null>(null);

  const action = (): BulkAction | null => {
    switch (kind) {
      case "tag":
        return field && value.trim() ? { kind, field, value: value.trim() } : null;
      case "set":
        return field
          ? { kind, field, value, type: collection.fields.find((f) => f.name === field)?.type }
          : null;
      case "move":
        return target ? { kind, collection: target } : null;
      case "crossskip":
        return dest ? { kind, dest, skip } : null;
      case "delete":
        return { kind };
    }
  };
  const act = action();
  const title =
    kind === "tag"
      ? `Tag ${plural(rows.length)}`
      : kind === "set"
        ? `Set a field on ${plural(rows.length)}`
        : kind === "crossskip"
          ? `Skip or un-skip cross-posts on ${plural(rows.length)}`
          : kind === "move"
            ? `Move ${plural(rows.length)}`
            : `Delete ${plural(rows.length)}?`;

  const apply = async () => {
    if (!act) return;
    setProgress([0, rows.length]);
    setOutcomes(await runBulk(bridge, siteId, rows, act, (d, t) => setProgress([d, t])));
    setProgress(null);
  };
  const close = () =>
    onClose(
      outcomes ? outcomes.filter((o) => o.result === "failed").map((o) => o.path) : undefined,
    );
  const busy = progress !== null;

  const counts = (r: BulkOutcome["result"]) =>
    (outcomes ?? []).filter((o) => o.result === r).length;
  const summary = (["done", "failed", "skipped"] as const)
    .filter((r) => counts(r) > 0)
    .map((r) => `${counts(r)} ${r}`)
    .join(", ");

  return (
    <Dialog
      open
      title={title}
      width={520}
      onOpenChange={(o) => {
        if (!o && !busy) close();
      }}
      actions={
        outcomes ? (
          <Button variant="primary" onPress={close}>
            Close
          </Button>
        ) : (
          <>
            <Button onPress={close} disabled={busy}>
              Cancel
            </Button>
            <Button
              variant={kind === "delete" ? "danger" : "primary"}
              onPress={() => void apply()}
              disabled={!act || busy}
            >
              {kind === "delete" ? `Delete ${plural(rows.length)}` : "Apply"}
            </Button>
          </>
        )
      }
    >
      {!outcomes && !busy && (
        <div className="pr-bulk-form">
          {kind === "delete" && <p>Each becomes a draft you publish to delete it.</p>}
          {(kind === "tag" || kind === "set") && (
            <>
              <label className="pr-field">
                <span>Field</span>
                <Select bare label="" value={field} onChange={(picked) => setField(picked)}>
                  <option value="">Choose a field</option>
                  {(kind === "tag" ? lists : scalars).map((f) => (
                    <option key={f.name} value={f.name}>
                      {f.label || f.name}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="pr-field">
                <span>Value</span>
                <input type="text" value={value} onChange={(e) => setValue(e.target.value)} />
              </label>
            </>
          )}
          {kind === "crossskip" && (
            <>
              <label className="pr-field">
                <span>Destination</span>
                <Select bare label="" value={dest} onChange={(picked) => setDest(picked)}>
                  <option value="">Choose a destination</option>
                  {crossDests.map((d) => (
                    <option key={d.id} value={d.id}>
                      {d.name}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="pr-field">
                <span>What to do</span>
                <Select
                  bare
                  label=""
                  value={skip ? "skip" : "unskip"}
                  onChange={(picked) => setSkip(picked === "skip")}
                >
                  <option value="skip">Skip it for these entries</option>
                  <option value="unskip">Un-skip it for these entries</option>
                </Select>
              </label>
              <p>Each becomes a draft; skipping is saved in the entry and kept when you publish.</p>
            </>
          )}
          {kind === "move" && (
            <label className="pr-field">
              <span>To collection</span>
              <Select bare label="" value={target} onChange={(picked) => setTarget(picked)}>
                <option value="">Choose a collection</option>
                {collections
                  .filter((c) => c.name !== collection.name)
                  .map((c) => (
                    <option key={c.name} value={c.name}>
                      {c.label || c.name}
                    </option>
                  ))}
              </Select>
            </label>
          )}
        </div>
      )}
      {busy && progress && (
        <div role="status">
          <Spinner label="Working" /> {progress[0]} of {progress[1]}
        </div>
      )}
      {outcomes && (
        <div role="status">
          <p>
            <strong>{summary}</strong>
          </p>
          <ul className="pr-bulk-results">
            {outcomes.map((o) => (
              <li key={o.path}>
                {o.title}: {WORD[o.result]}
                {o.detail ? ` (${o.detail})` : ""}
              </li>
            ))}
          </ul>
        </div>
      )}
    </Dialog>
  );
}
