import { createContext, useContext, type ReactNode } from "react";
import { createPortal } from "react-dom";

/** The full page's fixed footer, where every step's actions go. Null elsewhere (the dialog). */
export const FooterHostContext = createContext<HTMLElement | null>(null);

/**
 * A step's action row. On the full page it is shown in the flow's fixed footer, so the buttons
 * stay put while the step's content scrolls. Elsewhere it stays where it is written.
 */
export function StepActions({
  className = "",
  children,
}: {
  className?: string;
  children: ReactNode;
}) {
  const host = useContext(FooterHostContext);
  const row = <div className={`as-actions ${className}`.trim()}>{children}</div>;
  return host ? createPortal(row, host) : row;
}

/** A line of notes for a step (a link, a hint). On the full page it sits in the footer above the actions. */
export function StepNote({
  className = "",
  children,
}: {
  className?: string;
  children: ReactNode;
}) {
  const host = useContext(FooterHostContext);
  const note = <div className={`as-pane-note ${className}`.trim()}>{children}</div>;
  return host ? createPortal(note, host) : note;
}
