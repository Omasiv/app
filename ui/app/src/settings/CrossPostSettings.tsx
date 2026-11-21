import type { ReactNode } from "react";
import { DestRow, type DestTone } from "./DestRow";
import { Card } from "./ss";

/** One cross-post destination as the settings list shows it (ADR 0060). */
export interface CrossItem {
  key: string;
  name: string;
  icon: string;
  color: string;
  /** The status, in words. */
  pill: string;
  tone: DestTone;
  fact: string;
  /** Set up already: the button reads Edit, else Set up. */
  on: boolean;
  /** Extra actions on the row, such as "Sign in again". */
  extra?: ReactNode;
  /** The destination's settings, shown in the detail pane when it is selected. */
  panel: ReactNode;
  /** Sends the destination what it missed; shown under the settings once it is set up. */
  catchUp?: ReactNode;
}

/**
 * Cross-post destinations: one list and one detail pane. A new destination is one more item, not
 * one more panel. Under 760px the pane stacks below the list.
 */
export function CrossPostSettings({
  items,
  selected,
  onSelect,
  footer,
}: {
  items: CrossItem[];
  /** The key of the open destination, or "". */
  selected: string;
  /** Asks to open a destination (a key) or close the open one (""). */
  onSelect(key: string): void;
  footer?: ReactNode;
}) {
  const open = items.find((i) => i.key === selected);
  return (
    <div className="xs-split">
      <Card className="ow-card xs-list">
        {items.map((i) => (
          <DestRow
            key={i.key}
            bare
            name={i.name}
            icon={i.icon}
            iconColor={i.color}
            pill={i.pill}
            tone={i.tone}
            fact={i.fact}
            button={i.on ? "Edit" : "Set up"}
            extra={i.extra}
            open={i.key === selected}
            onToggle={() => onSelect(i.key === selected ? "" : i.key)}
          />
        ))}
        {footer}
      </Card>
      <div className="xs-detail">
        {open ? (
          <div role="group" aria-label={`${open.name} settings`} className="ow-panel xs-pane">
            {open.panel}
            {open.catchUp}
          </div>
        ) : (
          <p className="xs-hint">Pick a destination to see what it sends and when.</p>
        )}
      </div>
    </div>
  );
}
