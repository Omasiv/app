export const STEP_NAMES = ["Sign in", "Repository", "Set up", "Add"] as const;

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
