export const STEP_NAMES = ["Sign in", "Repository", "Set up", "Add"] as const;

/** Where the person is in adding a site: four dots, the current one named. */
export function StepDots({ at }: { at: number }) {
  return (
    <ol className="as-dots" aria-label={`Step ${at + 1} of ${STEP_NAMES.length}: ${STEP_NAMES[at]}`}>
      {STEP_NAMES.map((n, i) => (
        <li key={n} data-state={i < at ? "done" : i === at ? "now" : "next"} aria-current={i === at ? "step" : undefined}>
          <span className="as-dot" aria-hidden="true" />
          <span className="as-dot-name">{n}</span>
        </li>
      ))}
    </ol>
  );
}
