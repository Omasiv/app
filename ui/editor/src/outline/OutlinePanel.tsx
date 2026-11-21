import type { OutlineItem } from "./outline";

export interface OutlinePanelProps {
  items: OutlineItem[];
  /** The line the cursor is on; the heading it is under is marked. */
  currentLine?: number;
  onSelect(item: OutlineItem): void;
}

/** The headings of the entry being edited, to jump between. */
export function OutlinePanel({ items, currentLine, onSelect }: OutlinePanelProps) {
  let current = -1;
  if (currentLine !== undefined)
    items.forEach((it, i) => {
      if (it.line <= currentLine) current = i;
    });
  return (
    <nav className="pe-outline" aria-label="Outline">
      {items.length === 0 ? (
        <p className="pe-outline-empty">No headings yet</p>
      ) : (
        <ul>
          {items.map((it, i) => (
            <li key={`${it.line}`} style={{ paddingInlineStart: `${(it.level - 1) * 12}px` }}>
              <button
                type="button"
                data-level={it.level}
                aria-current={i === current ? "location" : undefined}
                onClick={() => onSelect(it)}
              >
                {it.text}
              </button>
            </li>
          ))}
        </ul>
      )}
    </nav>
  );
}
