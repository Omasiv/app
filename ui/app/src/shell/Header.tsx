import { Kbd } from "@pressroom/components";
import type { Ref } from "react";
import { usePalette } from "@pressroom/palette";

export interface Crumb {
  label: string;
  onClick?(): void;
  /** Shown with a leading ‹: this crumb is the way back out of the page. */
  back?: boolean;
}

export interface HeaderProps {
  /** Crumbs before the page title, e.g. the site and the collection. */
  crumbs: Crumb[];
  titleRef: Ref<HTMLSpanElement>;
  infoRef: Ref<HTMLDivElement>;
  actionsRef: Ref<HTMLDivElement>;
}

/** The bar above the main pane: navigation, window controls, where you are and what you can do. */
export function Header(p: HeaderProps) {
  const palette = usePalette();
  return (
    <header className="pr-header">
      <div className="pr-header-where">
        <nav className="pr-crumbs" aria-label="Breadcrumb">
          {p.crumbs.map((c, i) => (
            <span key={i} className="pr-crumb">
              {c.onClick ? (
                <button type="button" className="pr-no-drag" onClick={c.onClick}>
                  {c.back && <span aria-hidden="true">‹ </span>}
                  {c.label}
                </button>
              ) : (
                <span>{c.label}</span>
              )}
              <span aria-hidden="true" className="pr-crumb-sep">
                ›
              </span>
            </span>
          ))}
          <span ref={p.titleRef} className="pr-crumb-title" />
        </nav>
        <div ref={p.infoRef} className="pr-header-info" />
      </div>
      <button
        type="button"
        className="pr-search pr-no-drag"
        aria-label="Search"
        title="Search or run a command (⌘K)"
        onClick={() => palette.open()}
      >
        <svg viewBox="0 0 16 16" aria-hidden="true">
          <circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" />
          <path d="m10.5 10.5 3 3" stroke="currentColor" />
        </svg>
        <span>Search or run a command</span>
        <Kbd aria-hidden>⌘K</Kbd>
      </button>
      <div ref={p.actionsRef} className="pr-header-group pr-header-actions pr-no-drag" />
    </header>
  );
}
