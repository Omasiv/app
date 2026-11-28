import { useState } from "react";
import { RowButton } from "@pressroom/components";
import type { OutlineItem } from "./outline";

export interface OutlineRailProps {
  items: OutlineItem[];
  /** The line the cursor is on; the heading it is under is the lit bar. */
  currentLine?: number;
  onSelect(item: OutlineItem): void;
}

/**
 * The headings as a rail of short bars beside the page: longer for higher levels, the current one
 * lit. Hovering or tabbing onto the rail opens the headings' words to jump by.
 */
export function OutlineRail({ items, currentLine, onSelect }: OutlineRailProps) {
  const [open, setOpen] = useState(false);
  if (items.length === 0) return null;
  let current = -1;
  if (currentLine !== undefined)
    items.forEach((it, i) => {
      if (it.line <= currentLine) current = i;
    });
  return (
    <nav
      className="pe-rail"
      aria-label="Outline"
      data-open={open || undefined}
      onMouseEnter={() => setOpen(true)}
      onMouseLeave={() => setOpen(false)}
      onFocus={() => setOpen(true)}
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) setOpen(false);
      }}
    >
      <ul>
        {items.map((it, i) => (
          <li key={it.line}>
            <RowButton
              appearance="rail"
              level={it.level}
              railOpen={open}
              aria-current={i === current ? "location" : undefined}
              selected={i === current}
              onPress={() => onSelect(it)}
              railLabel={
                <span style={{ paddingInlineStart: `${(it.level - 1) * 10}px` }}>{it.text}</span>
              }
            />
          </li>
        ))}
      </ul>
    </nav>
  );
}
