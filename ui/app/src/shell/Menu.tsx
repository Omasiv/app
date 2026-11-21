import { useEffect, useRef, useState, type ReactNode } from "react";

export interface MenuItem {
  label: string;
  onSelect(): void;
  disabled?: boolean;
  /** Why it is off, or what it does. */
  title?: string;
  danger?: boolean;
}

export interface MenuProps {
  /** The trigger's accessible name, e.g. "More actions". */
  label: string;
  items: MenuItem[];
  /** What the trigger shows; a kebab by default. */
  children?: ReactNode;
  align?: "start" | "end";
  className?: string;
}

const KEBAB = (
  <svg viewBox="0 0 16 16" aria-hidden="true" width="14" height="14">
    <circle cx="8" cy="3" r="1.3" fill="currentColor" />
    <circle cx="8" cy="8" r="1.3" fill="currentColor" />
    <circle cx="8" cy="13" r="1.3" fill="currentColor" />
  </svg>
);

/** A button that opens a short list of actions; closes on a pick, Escape or a click elsewhere. */
export function Menu({ label, items, children, align = "end", className }: MenuProps) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLSpanElement>(null);
  useEffect(() => {
    if (!open) return;
    const away = (e: MouseEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false);
    };
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", away);
    document.addEventListener("keydown", key);
    return () => {
      document.removeEventListener("mousedown", away);
      document.removeEventListener("keydown", key);
    };
  }, [open]);
  return (
    <span ref={root} className={`pr-menu${className ? ` ${className}` : ""}`}>
      <button
        type="button"
        className="pr-menu-trigger pr-no-drag"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        {children ?? KEBAB}
      </button>
      {open && (
        <div role="menu" aria-label={label} className={`pr-menu-list pr-menu-${align}`}>
          {items.map((i) => (
            <button
              key={i.label}
              type="button"
              role="menuitem"
              disabled={i.disabled}
              title={i.title}
              className={i.danger ? "pr-menu-danger" : undefined}
              onClick={() => {
                setOpen(false);
                i.onSelect();
              }}
            >
              {i.label}
            </button>
          ))}
        </div>
      )}
    </span>
  );
}
