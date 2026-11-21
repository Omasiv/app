export const STEP_NAMES = ["Sign in", "Repository", "Set up", "Add"] as const;
export const STEP_SUBS = [
  "GitHub or another host",
  "Where your site lives",
  "Name and folder",
  "Download and look around",
] as const;

/** Four bars, the way through filled in, with the current step named: the sheet's progress. */
export function StepDots({ at }: { at: number }) {
  return (
    <span
      className="as-bars"
      role="group"
      aria-label={`Step ${at + 1} of ${STEP_NAMES.length}: ${STEP_NAMES[at]}`}
    >
      {STEP_NAMES.map((n, i) => (
        <i key={n} data-state={i < at ? "done" : i === at ? "on" : "next"} />
      ))}
      <span>{STEP_NAMES[at]}</span>
    </span>
  );
}

/** First run: the steps down the left of the page, as a list. `at` 4 = all done. */
export function StepList({ at }: { at: number }) {
  return (
    <nav className="as-steps" aria-label="Setup steps">
      <div className="as-lights" aria-hidden="true" />
      <div className="as-steps-brand">Set up</div>
      {STEP_NAMES.map((n, i) => (
        <div
          key={n}
          className="as-st"
          data-state={i < at ? "done" : i === at ? "now" : "next"}
          aria-current={i === at ? "step" : undefined}
        >
          <span className="as-st-c" aria-hidden="true">
            {i < at ? "✓" : i + 1}
          </span>
          <span>
            {n}
            <small>{STEP_SUBS[i]}</small>
          </span>
        </div>
      ))}
      <p className="as-trust">
        No server in between. The app talks to your git host directly, and your sign-in stays in the
        system keychain.
      </p>
    </nav>
  );
}
