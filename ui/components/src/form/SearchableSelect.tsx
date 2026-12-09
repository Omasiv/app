import { useState, type CSSProperties } from "react";
import { Popover } from "../overlay";
import { SearchPill } from "../controls/SearchPill";
import { ChevronsUpDownIcon } from "../icons";

export interface SearchableOption {
  value: string;
  label: string;
  /** How the option is drawn in its list, e.g. in its own font. */
  style?: CSSProperties;
}

export interface SearchableSelectProps {
  /** The picker's name, read by screen readers and shown in the search box's label. */
  label: string;
  value: string;
  options: SearchableOption[];
  onChange(value: string): void;
  /** Fill the width of the row the picker sits in. */
  fill?: boolean;
  /** Shown when the options are not in yet. */
  emptyLabel?: string;
}

/**
 * A pill that opens a searchable list. Typing filters the list, Enter takes the first match, and
 * each choice is drawn in its own style (a font, for a font picker). Lists of hundreds are fine.
 */
export function SearchableSelect({
  label,
  value,
  options,
  onChange,
  fill = false,
  emptyLabel = "No match",
}: SearchableSelectProps) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const current = options.find((o) => o.value === value);
  const q = query.trim().toLowerCase();
  const shown = q ? options.filter((o) => o.label.toLowerCase().includes(q)) : options;

  const close = () => {
    setOpen(false);
    setQuery("");
  };
  const choose = (v: string) => {
    onChange(v);
    close();
  };

  return (
    <Popover
      label={label}
      placement="bottom"
      open={open}
      onOpenChange={(next) => (next ? setOpen(true) : close())}
      trigger={
        <button
          type="button"
          className={`ctl-search-select${fill ? " ctl-search-select-fill" : ""}`}
          aria-label={label}
          aria-haspopup="listbox"
          aria-expanded={open}
          // The row layout is set inline: the popover's own View styles would otherwise stack the
          // chevron under the name.
          style={{
            display: fill ? "flex" : "inline-flex",
            flexDirection: "row",
            alignItems: "center",
            ...current?.style,
          }}
          onClick={() => (open ? close() : setOpen(true))}
        >
          <span className="ctl-search-select-value">{current?.label ?? value}</span>
          <ChevronsUpDownIcon
            size={14}
            style={{
              display: "block",
              flexShrink: 0,
              color: "var(--muted)",
              pointerEvents: "none",
            }}
          />
        </button>
      }
    >
      <div className="ctl-search-select-panel">
        <SearchPill
          label={`Search ${label.toLowerCase()}`}
          value={query}
          onChange={setQuery}
          placeholder="Search"
          autoFocus
          onSubmit={() => {
            if (shown[0]) choose(shown[0].value);
            return true;
          }}
        />
        <ul role="listbox" aria-label={label} className="ctl-search-select-list">
          {shown.map((o) => (
            <li key={o.value}>
              <button
                type="button"
                role="option"
                aria-selected={o.value === value}
                style={o.style}
                onClick={() => choose(o.value)}
              >
                {o.label}
              </button>
            </li>
          ))}
          {shown.length === 0 && <li className="ctl-search-select-none">{emptyLabel}</li>}
        </ul>
      </div>
    </Popover>
  );
}
