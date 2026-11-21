import { useEffect, useRef } from "react";
import type { Bridge } from "@pressroom/bridge";
import type { AddJob } from "./addJob";

export const ADD_STEPS = [
  {
    id: "validating",
    label: "Checking access",
    sub: "Making sure the repository can be read and written.",
  },
  {
    id: "cloning",
    label: "Downloading a copy",
    sub: "A copy of the repository is kept on this device.",
  },
  {
    id: "checking",
    label: "Checking the site",
    sub: "Looking for the folder and the app's access.",
  },
  { id: "registering", label: "Adding it to the app", sub: "Almost there." },
] as const;

type Row = "done" | "active" | "waiting" | "failed";

export function rowStates(job: AddJob): Row[] {
  const at = ADD_STEPS.findIndex((s) => s.id === job.phase);
  return ADD_STEPS.map((_, i) => {
    if (job.status === "done") return "done";
    if (job.status === "failed")
      return i < Math.max(at, 0) ? "done" : i === Math.max(at, 0) ? "failed" : "waiting";
    if (job.status === "cancelled") return i < Math.max(at, 0) ? "done" : "waiting";
    return at < 0
      ? i === 0
        ? "active"
        : "waiting"
      : i < at
        ? "done"
        : i === at
          ? "active"
          : "waiting";
  });
}

export interface AddingStepProps {
  bridge: Bridge;
  job: AddJob;
  onCancel(): void;
  onBack(): void;
  onRetry(): void;
  /** Keep using the app while it finishes. */
  onBackground?(): void;
}

/** The copy being made: named steps, no percentage (git reports no byte counts), cancel at any point. */
export function AddingStep({
  bridge,
  job,
  onCancel,
  onBack,
  onRetry,
  onBackground,
}: AddingStepProps) {
  const head = useRef<HTMLHeadingElement>(null);
  useEffect(() => head.current?.focus(), [job.status]);
  const rows = rowStates(job);
  const f = job.failure;
  const cancelled = job.status === "cancelled";
  const failed = job.status === "failed";
  return (
    <section className="as-step" aria-labelledby="as-adding-title">
      <h1 id="as-adding-title" ref={head} tabIndex={-1} className="as-focus">
        {failed ? f?.title : cancelled ? "Adding was cancelled" : `Adding ${job.label}`}
      </h1>
      {failed && (
        <p role="alert" className="as-fail">
          {f?.text}
        </p>
      )}
      {cancelled && (
        <p role="status" className="as-fail">
          Cancelled. The partial copy was deleted, and your choices are kept if you want to try
          again.
        </p>
      )}
      <ol className="as-rows" aria-label="Steps">
        {ADD_STEPS.map((s, i) => (
          <li
            key={s.id}
            data-state={rows[i]}
            aria-current={rows[i] === "active" ? "step" : undefined}
          >
            <span className="as-mark" aria-hidden="true">
              {rows[i] === "done" ? "✓" : rows[i] === "failed" ? "!" : ""}
            </span>
            <span>
              <strong>{s.label}</strong>
              <small>
                {rows[i] === "failed"
                  ? "Stopped here."
                  : rows[i] === "waiting" && !cancelled
                    ? "Waiting"
                    : s.sub}
              </small>
            </span>
            {rows[i] === "active" && <span className="as-bar" aria-hidden="true" />}
          </li>
        ))}
      </ol>
      <p className="as-sr" role="status" aria-live="polite">
        {job.status === "running" ? ADD_STEPS.find((s) => s.id === job.phase)?.label : ""}
      </p>
      <div className="as-actions as-split">
        <small>
          {job.status === "running"
            ? "Git doesn't report how much is left, so there is no percentage."
            : ""}
        </small>
        <span>
          {job.status === "running" && (
            <>
              {onBackground && (
                <button type="button" onClick={onBackground}>
                  Keep using the app
                </button>
              )}
              <button type="button" onClick={onCancel}>
                Cancel
              </button>
            </>
          )}
          {(failed || cancelled) && (
            <button type="button" onClick={onBack}>
              Back
            </button>
          )}
          {failed && f?.kind === "not-installed" && f.installUrl && (
            <button type="button" onClick={() => void bridge.openUrl(f.installUrl!)}>
              Install ↗
            </button>
          )}
          {(failed || cancelled) && (
            <button type="button" className="pr-primary" onClick={onRetry}>
              Try again
            </button>
          )}
        </span>
      </div>
    </section>
  );
}
