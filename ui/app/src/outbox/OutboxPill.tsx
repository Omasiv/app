import type { OutboxState } from "@pressroom/bridge";
import { needsYou } from "./words";

/** The list page's pill for the site's queue; it shows only while the queue has something. */
export function OutboxPill({ state, onOpen }: { state: OutboxState | null; onOpen(): void }) {
  if (!state || state.total === 0) return null;
  const left = state.total - state.done;
  const bad = state.jobs.filter(needsYou).length;
  const label =
    left > 0
      ? `Outbox, ${left} to go${bad ? `, ${bad} need you` : ""}`
      : bad
        ? `Outbox, ${bad} need you`
        : "Outbox, all done";
  return (
    <button
      type="button"
      className="pr-pill-btn"
      aria-label={label}
      title="Cross-posts waiting to go out"
      onClick={onOpen}
    >
      Outbox
      <span className="pr-seg-count">{left > 0 ? left : bad > 0 ? bad : "✓"}</span>
    </button>
  );
}
