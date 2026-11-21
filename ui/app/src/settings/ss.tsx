import { createContext, useContext, useEffect, useRef, type ReactNode } from "react";
import { useDirtyGuard } from "../shell/dirty";

/** Building blocks of the site settings page, as in the canvas: titled sections of rows in a module. */
export function Sec({
  title,
  desc,
  children,
}: {
  title: string;
  desc?: string;
  children: ReactNode;
}) {
  return (
    <section className="ss-sec" aria-label={title}>
      <h3>{title}</h3>
      {desc && <p>{desc}</p>}
      {children}
    </section>
  );
}

export function Card({
  children,
  danger,
  className = "",
}: {
  children: ReactNode;
  danger?: boolean;
  className?: string;
}) {
  return (
    <div className={`pr-module ss-card${danger ? " ss-danger" : ""} ${className}`}>{children}</div>
  );
}

/** A row: an optional key, the value (with an optional small line under it), and what you can do. */
export function Row({
  k,
  children,
  sub,
  action,
}: {
  k?: string;
  children?: ReactNode;
  sub?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="ss-rw">
      {k && <span className="ss-k">{k}</span>}
      <span className="ss-v">
        {children}
        {sub && <small>{sub}</small>}
      </span>
      {action}
    </div>
  );
}

export type Tone = "g" | "a" | "r" | "n" | "b";
export const Chip = ({ tone = "n", children }: { tone?: Tone; children: ReactNode }) => (
  <span className={`ss-chip ss-c-${tone}`}>{children}</span>
);

export function Toggle({
  on,
  label,
  onChange,
  disabled,
}: {
  on: boolean;
  label: string;
  onChange(on: boolean): void;
  disabled?: boolean;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      disabled={disabled}
      className={`ss-tg${on ? " on" : ""}`}
      onClick={() => onChange(!on)}
    />
  );
}

export function Seg<T extends string>({
  value,
  options,
  onChange,
  label,
}: {
  value: T;
  options: { id: T; label: string }[];
  onChange(v: T): void;
  label: string;
}) {
  return (
    <div className="ss-seg" role="radiogroup" aria-label={label}>
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          role="radio"
          aria-checked={o.id === value}
          className={o.id === value ? "on" : ""}
          onClick={() => onChange(o.id)}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}

export function Note({
  tone = "i",
  children,
  action,
  role,
}: {
  tone?: "a" | "r" | "i" | "g";
  children: ReactNode;
  action?: ReactNode;
  role?: string;
}) {
  return (
    <div className={`ss-note ss-n-${tone}`} role={role}>
      <span className="ss-g">{children}</span>
      {action}
    </div>
  );
}

/** The tab being edited tells the header whether it has unsaved changes and how to save them. */
export interface SaveState {
  dirty: boolean;
  busy: boolean;
  save(): void | Promise<void>;
}
export const SaveContext = createContext<((s: SaveState | null) => void) | null>(null);

/** Registers a tab's save with the header's "Save changes" button while the tab is shown. */
export function useHeaderSave(state: SaveState) {
  const set = useContext(SaveContext);
  const ref = useRef(state);
  ref.current = state;
  useEffect(() => {
    set?.({ dirty: state.dirty, busy: state.busy, save: () => ref.current.save() });
  }, [set, state.dirty, state.busy]);
  useEffect(() => () => set?.(null), [set]);
  // Leaving the tab with unsaved changes asks first. These saves report problems on screen instead of
  // throwing, so "it worked" is the form no longer being dirty once the save has settled.
  useDirtyGuard("settings", {
    dirty: state.dirty,
    label: "these settings",
    save: async () => {
      await ref.current.save();
      await new Promise((r) => setTimeout(r, 0));
      return !ref.current.dirty;
    },
  });
}
