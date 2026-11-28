import type { ReactNode } from "react";
import { RowButton } from "@pressroom/components";
import type { DestTone } from "./DestRow";

/** One destination as the Open web list shows it (ADR 0060). */
export interface CrossItem {
  key: string;
  /** The list heading it sits under, such as "Publish" or "Cross-post". */
  group?: string;
  name: string;
  icon: string;
  color: string;
  /** The status, in words. */
  pill: string;
  tone: DestTone;
  fact: string;
  /** Set up already: the row reads Edit, else Set up. */
  on: boolean;
  /** Can't be opened yet. */
  locked?: boolean;
  /** Extra actions, such as "Sign in again"; shown in the pane's header. */
  extra?: ReactNode;
  /** The destination's settings, shown in the detail pane when it is selected. */
  panel: ReactNode;
  /** Sends the destination what it missed; shown under the settings once it is set up. */
  catchUp?: ReactNode;
}

/**
 * Open web destinations: one list and one detail pane in one card. A new destination is one more
 * row, not one more panel. The card fills the page down to the bottom (open-web.css); the pane scrolls.
 * Under 760px the pane stacks below the list.
 */
export function CrossPostSettings({
  items,
  selected,
  onSelect,
  footer,
}: {
  items: CrossItem[];
  /** The key of the chosen destination, or "" for the first. */
  selected: string;
  /** Asks to show a destination. */
  onSelect(key: string): void;
  footer?: ReactNode;
}) {
  const open = items.find((i) => i.key === selected && !i.locked) ?? items.find((i) => !i.locked);
  const groups: string[] = [];
  for (const i of items) if (!groups.includes(i.group ?? "")) groups.push(i.group ?? "");
  const row = (i: CrossItem) => {
    const isOpen = i.key === open?.key;
    return (
      <div key={i.key} role="group" aria-label={i.name}>
        <RowButton
          appearance="listRow"
          aria-label={`${i.on ? "Edit" : "Set up"} ${i.name}`}
          selected={isOpen}
          aria-current={isOpen || undefined}
          disabled={i.locked}
          onPress={() => !isOpen && onSelect(i.key)}
        >
          <span className="xs-dot" style={{ background: i.color }} aria-hidden="true">
            {i.icon}
          </span>
          <span className="xs-nm">{i.name}</span>
          <span className={`ow-pill ow-${i.tone}`}>{i.pill}</span>
        </RowButton>
      </div>
    );
  };
  return (
    <div className="xs-split">
      <nav className="xs-list" aria-label="Destinations">
        {groups.map((g) =>
          g ? (
            <section key={g} aria-label={g} className="xs-group">
              <h4 className="xs-gh">{g}</h4>
              {items.filter((i) => i.group === g).map(row)}
            </section>
          ) : (
            items.filter((i) => !i.group).map(row)
          ),
        )}
        {footer}
      </nav>
      <div className="xs-detail">
        {open && (
          <div key={open.key} role="group" aria-label={`${open.name} settings`} className="xs-pane">
            <header className="xs-head">
              <h3>{open.name}</h3>
              <span className={`ow-pill ow-${open.tone}`}>{open.pill}</span>
              <span className="xs-fact">{open.fact}</span>
              {open.extra}
            </header>
            {open.panel}
            {open.catchUp && <section className="xs-card">{open.catchUp}</section>}
          </div>
        )}
      </div>
    </div>
  );
}
