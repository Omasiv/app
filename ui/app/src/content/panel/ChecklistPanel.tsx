import { Badge, Button } from "@omasiv/components";
import { CHECK_BADGE } from "./words";

export type CheckState = "ok" | "warn" | "pending";

export interface CheckRow {
  id: string;
  label: string;
  state: CheckState;
  /** What the state says, e.g. "2 broken". */
  detail: string;
  /** Offered when something needs doing here. */
  action?: { label: string; onPress(): void };
}

/** What to check before the entry is published. Each row says where its problem is. */
export function ChecklistPanel({ rows }: { rows: CheckRow[] }) {
  return (
    <div className="pr-checklist">
      <h3>Before you publish</h3>
      <ul>
        {rows.map((r) => (
          <li key={r.id} className="pr-check" data-state={r.state}>
            <span className="pr-check-main">
              <span className="pr-check-label">{r.label}</span>
              <span className="pr-muted">{r.detail}</span>
            </span>
            <span className="pr-check-side">
              <Badge state={CHECK_BADGE[r.state].state}>{CHECK_BADGE[r.state].text}</Badge>
              {r.action && (
                <Button size="small" variant="link" onPress={r.action.onPress}>
                  {r.action.label}
                </Button>
              )}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}
