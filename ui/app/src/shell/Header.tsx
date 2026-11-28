import { Button, IconButton, Kbd, Pill, RowButton } from "@pressroom/components";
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
  /** Whether the sidebar is open; the toggle sits at the header's start, so it never moves. */
  sidebarShown: boolean;
  onToggleSidebar(): void;
}

/** The bar above the main pane: navigation, window controls, where you are and what you can do. */
export function Header(p: HeaderProps) {
  const palette = usePalette();
  return (
    <header className="pr-header">
      {/* After the macOS window buttons (room kept for them in CSS), before where you are. */}
      <span className="pr-header-lead pr-no-drag">
        <IconButton
          label={p.sidebarShown ? "Hide sidebar" : "Show sidebar"}
          title={p.sidebarShown ? "Hide sidebar (⌘\\)" : "Show sidebar (⌘\\)"}
          aria-expanded={p.sidebarShown}
          onPress={p.onToggleSidebar}
        >
          <svg viewBox="0 0 16 16" aria-hidden="true">
            <rect x="1.5" y="2.5" width="13" height="11" rx="2" fill="none" stroke="currentColor" />
            <line x1="6" y1="2.5" x2="6" y2="13.5" stroke="currentColor" />
          </svg>
        </IconButton>
      </span>
      <div className="pr-header-where">
        <nav className="pr-crumbs" aria-label="Breadcrumb">
          {p.crumbs.map((c, i) => (
            <span key={i} className="pr-crumb">
              {c.onClick ? (
                <span className="pr-no-drag">
                  <Button variant="ghost" size="small" onPress={c.onClick}>
                    {c.back && <span aria-hidden="true">‹ </span>}
                    {c.label}
                  </Button>
                </span>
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
      <div className="pr-search pr-no-drag">
        <Pill width="100%">
          <RowButton
            aria-label="Search"
            title="Search or run a command (⌘K)"
            onPress={() => (palette.isOpen ? palette.close() : palette.open())}
          >
            <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
              <circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" />
              <path d="m10.5 10.5 3 3" stroke="currentColor" />
            </svg>
            <span className="pr-search-text">Search or run a command</span>
            <Kbd aria-hidden>⌘K</Kbd>
          </RowButton>
        </Pill>
      </div>
      <div ref={p.actionsRef} className="pr-header-group pr-header-actions pr-no-drag" />
    </header>
  );
}
