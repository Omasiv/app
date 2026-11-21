import type { CrossDest, OutboxJobState } from "@pressroom/bridge";
import { destinationFor, statusOf, type StatusKey } from "../../crosspost";
import { jobWord } from "../../outbox/words";

/** What the list's filter can pick: entries with at least one destination in this state. */
export type CrossFilter = "" | "none" | "failed" | "out" | "skipped";

export const CROSS_FILTERS: Array<{ id: CrossFilter; label: string }> = [
  { id: "", label: "All" },
  { id: "none", label: "Not posted" },
  { id: "failed", label: "Failed" },
  { id: "out", label: "Signed out" },
  { id: "skipped", label: "Skipped" },
];

interface Cell {
  id: string;
  name: string;
  mark1: string;
  word: string;
  mark: string;
  tone: string;
  key: StatusKey | OutboxJobState;
}

/** One destination of one row: the Outbox's word when it has one, else the entry's status. */
function cellOf(d: CrossDest, hasDraft: boolean): Cell {
  const dd = destinationFor(d.id, d.name);
  const name = dd.name;
  const mark1 = dd.mark;
  if (d.queued) {
    const key = d.queued as OutboxJobState;
    const w = jobWord(key);
    return { id: d.id, name, mark1, word: w.word, mark: w.mark, tone: w.tone, key };
  }
  const s = statusOf(d, { draft: hasDraft });
  return { id: d.id, name, mark1, word: s.word, mark: s.mark, tone: s.tone, key: s.key };
}

/** Whether a row has a destination in the filtered state. */
export function matchesCross(
  dests: CrossDest[] | undefined,
  f: CrossFilter,
  hasDraft: boolean,
): boolean {
  if (!f) return true;
  return (dests ?? []).some((d) => {
    const c = cellOf(d, hasDraft);
    if (f === "none") return c.key === "none" || c.key === "will";
    if (f === "failed") return c.key === "failed";
    if (f === "out") return c.key === "out" || c.key === "signedout";
    return c.key === "skipped";
  });
}

/** The status column: one small chip per destination, a word and a mark, never colour alone. */
export function CrossCell({
  dests,
  hasDraft,
}: {
  dests: CrossDest[] | undefined;
  hasDraft: boolean;
}) {
  if (!dests?.length) return <span className="pr-row-cross" />;
  return (
    <span className="pr-row-cross">
      {dests.map((d) => {
        const c = cellOf(d, hasDraft);
        return (
          <span
            key={c.id}
            className={`pr-xchip pr-xchip-${c.tone}`}
            title={`${c.name}: ${c.word}`}
            aria-label={`${c.name}: ${c.word}`}
          >
            <span aria-hidden="true">{c.mark1}</span>
            {c.mark && (
              <span className="pr-xchip-mark" aria-hidden="true">
                {c.mark}
              </span>
            )}
          </span>
        );
      })}
    </span>
  );
}
