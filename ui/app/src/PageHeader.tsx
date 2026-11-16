import { createContext, useContext, type ReactNode } from "react";
import { createPortal } from "react-dom";

/** Where the app's header bar takes a page's title, info and actions. */
export interface HeaderSlots {
  title: HTMLElement | null;
  info: HTMLElement | null;
  actions: HTMLElement | null;
}

export const HeaderSlotsContext = createContext<HeaderSlots | null>(null);

export interface PageHeaderProps {
  title: ReactNode;
  /** State to show beside the title, e.g. Draft and "Unsaved changes". */
  info?: ReactNode;
  /** The page's buttons. */
  actions?: ReactNode;
}

/**
 * A page's title, info and actions. Inside the app they go into the header
 * bar; a page shown on its own (tests, other shells) draws them as a row.
 */
export function PageHeader({ title, info, actions }: PageHeaderProps) {
  const slots = useContext(HeaderSlotsContext);
  if (slots?.title && slots.info && slots.actions) {
    return (
      <>
        {createPortal(<h1 className="pr-header-title">{title}</h1>, slots.title)}
        {info && createPortal(info, slots.info)}
        {actions && createPortal(actions, slots.actions)}
      </>
    );
  }
  return (
    <div className="pr-row pr-page-head">
      <h1>{title}</h1>
      {info}
      <span className="pr-spacer" />
      {actions}
    </div>
  );
}
