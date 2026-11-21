import type { FieldIssue } from "@pressroom/bridge";

export interface ValidationListProps {
  issues: FieldIssue[];
  /** Moves to a field (its name, or "object.field"). */
  onGoTo(field: string): void;
}

/** Everything that is wrong with the entry being edited, each with a way to the field. */
export function ValidationList({ issues, onGoTo }: ValidationListProps) {
  if (issues.length === 0) return null;
  const n = issues.length;
  return (
    <div className="pf-validation" role="group" aria-label="Validation">
      <p>
        {n} {n === 1 ? "thing" : "things"} to fix in this entry
      </p>
      <ul>
        {issues.map((i) => (
          <li key={`${i.field}:${i.rule}`}>
            <span>{i.message}</span>
            <button type="button" aria-label={`Go to ${i.field}`} onClick={() => onGoTo(i.field)}>
              Go to field
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
