import { useId, type ReactNode } from "react";

export type DestTone = "ok" | "off" | "warn";

/** One destination in the Open web tab: a one-line summary that unfolds its settings underneath. */
export function DestRow({
  name,
  icon,
  iconColor,
  pill,
  tone,
  fact,
  open,
  onToggle,
  small,
  locked,
  button,
  extra,
  bare,
  children,
}: {
  name: string;
  /** One or two letters shown in the badge. */
  icon?: string;
  iconColor?: string;
  /** The status, in words: "On", "Off", "Signed out". */
  pill: string;
  tone: DestTone;
  fact: string;
  open: boolean;
  onToggle(): void;
  /** A sub-row of the one above it. */
  small?: boolean;
  /** Can't be opened yet (the button is disabled). */
  locked?: boolean;
  /** The closed button: "Set up" when off, "Edit" when on. */
  button: "Set up" | "Edit";
  /** Extra actions on the row itself, such as "Sign in again". */
  extra?: ReactNode;
  /** The settings show elsewhere (a detail pane): the row does not unfold them. */
  bare?: boolean;
  children?: ReactNode;
}) {
  const panelId = useId();
  const verb = open ? "Close" : button;
  return (
    <div role="group" aria-label={name} className={`ow-dest${small ? " ow-sm" : ""}`}>
      <div className="ow-row">
        {icon && (
          <span className="ow-ico" style={{ background: iconColor }} aria-hidden="true">
            {icon}
          </span>
        )}
        <span className="ow-main">
          <b className="ow-name">{name}</b>
          <span className="ow-fact">{fact}</span>
        </span>
        <span className={`ow-pill ow-${tone}`}>{pill}</span>
        {extra}
        <button
          type="button"
          className={`ow-btn${open ? " focus" : ""}`}
          aria-label={`${verb} ${name}`}
          aria-expanded={open}
          aria-controls={bare ? undefined : panelId}
          disabled={locked}
          onClick={onToggle}
        >
          {verb}
          <svg
            className="ow-chev"
            viewBox="0 0 12 12"
            aria-hidden="true"
            style={{ transform: open ? "rotate(180deg)" : undefined }}
          >
            <path d="M2.5 4.5 6 8l3.5-3.5" fill="none" stroke="currentColor" strokeWidth="1.6" />
          </svg>
        </button>
      </div>
      {open && !bare && (
        <div id={panelId} role="group" aria-label={`${name} settings`} className="ow-panel">
          {children}
        </div>
      )}
    </div>
  );
}
