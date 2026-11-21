import { cloneLabels } from "../activity";

/** The steps adding a site goes through, in order. Git gives no byte counts, so the ring shows steps, not a percentage. */
export const CLONE_STEPS = ["validating", "cloning", "checking", "registering"] as const;

const R = 16;
const C = 2 * Math.PI * R;

/** A ring that fills as adding a site moves through its steps; the current step turns. */
export function CloneRing({ phase }: { phase: string }) {
  const at = CLONE_STEPS.indexOf(phase as (typeof CLONE_STEPS)[number]);
  const done = phase === "completed";
  const filled = done ? 1 : at < 0 ? 0 : (at + 1) / CLONE_STEPS.length;
  const active = at >= 0;
  const failed = phase === "failed";
  return (
    <div className="pr-ring" role={failed ? "alert" : "status"} data-phase={phase}>
      <svg
        viewBox="0 0 40 40"
        width="40"
        height="40"
        aria-hidden="true"
        className={active ? "pr-ring-turn" : undefined}
      >
        <circle cx="20" cy="20" r={R} className="pr-ring-track" />
        <circle
          cx="20"
          cy="20"
          r={R}
          className="pr-ring-arc"
          strokeDasharray={`${C * filled} ${C}`}
          transform="rotate(-90 20 20)"
        />
      </svg>
      <span>
        {cloneLabels[phase] ?? phase}
        {active && (
          <small className="pr-muted">
            {" "}
            · step {at + 1} of {CLONE_STEPS.length}
          </small>
        )}
      </span>
    </div>
  );
}
