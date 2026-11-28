import type { OutboxState } from "@pressroom/bridge";
import { Button } from "@pressroom/components";
import { needsYou } from "./words";

/** The list page's pill for the site's queue; it shows only while the queue has something. */
export function OutboxPill({
  state,
  always = false,
  onOpen,
}: {
  state: OutboxState | null;
  /** Show it even when nothing is queued: the way into the Outbox for a site that cross-posts. */
  always?: boolean;
  onOpen(): void;
}) {
  const empty = !state || state.total === 0;
  if (empty && !always) return null;
  const left = state ? state.total - state.done : 0;
  const bad = state ? state.jobs.filter(needsYou).length : 0;
  const label = empty
    ? "Outbox"
    : left > 0
      ? `Outbox, ${left} to go${bad ? `, ${bad} need you` : ""}`
      : bad
        ? `Outbox, ${bad} need you`
        : "Outbox, all done";
  return (
    <Button size="small" aria-label={label} title="Cross-posts waiting to go out" onPress={onOpen}>
      Outbox
      {!empty && <span className="pr-seg-count">{left > 0 ? left : bad > 0 ? bad : "✓"}</span>}
    </Button>
  );
}
