import { useId, useState, type ReactNode } from "react";

export interface ExpandPillProps {
  /** The accessible name of the pill and of its toggle, e.g. "Legend". */
  label: string;
  /** What shows while the pill is collapsed, e.g. a row of swatches. */
  summary: ReactNode;
  /** What shows once it is open: on hover or keyboard focus, or while it is pinned. */
  children: ReactNode;
  /** Controlled pin state. Leave out to let the pill keep its own. */
  pinned?: boolean;
  defaultPinned?: boolean;
  onPinnedChange?(pinned: boolean): void;
}

/**
 * A small floating pill that opens into a panel. Hover (or keyboard focus on its button) opens
 * it with a transition; pressing the button pins it open or closed again. The page places it.
 */
export function ExpandPill({
  label,
  summary,
  children,
  pinned,
  defaultPinned = false,
  onPinnedChange,
}: ExpandPillProps) {
  const [own, setOwn] = useState(defaultPinned);
  const on = pinned ?? own;
  const panel = useId();
  const toggle = () => {
    if (pinned === undefined) setOwn(!on);
    onPinnedChange?.(!on);
  };
  return (
    <div className="ctl-expand" data-pinned={on ? "true" : "false"}>
      <div className="ctl-expand-panel" id={panel} role="group" aria-label={label}>
        <div className="ctl-expand-inner">{children}</div>
      </div>
      <button
        type="button"
        className="ctl-expand-toggle"
        aria-expanded={on}
        aria-controls={panel}
        aria-label={label}
        onClick={toggle}
      >
        {summary}
      </button>
    </div>
  );
}
