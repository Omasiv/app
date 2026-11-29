import { Button, CommandPaletteButton, IconButton, SidebarIcon } from "@omasiv/components";
import type { Ref } from "react";
import { usePalette } from "@omasiv/palette";
import { AppMark } from "./AppMark";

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
          <SidebarIcon />
        </IconButton>
      </span>
      <div className="pr-header-where">
        <AppMark />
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
      <CommandPaletteButton
        className="pr-search pr-no-drag"
        label="Search or run a command"
        ariaLabel="Search"
        shortcut="⌘K"
        onPress={() => (palette.isOpen ? palette.close() : palette.open())}
      />
      <div ref={p.actionsRef} className="pr-header-group pr-header-actions pr-no-drag" />
    </header>
  );
}
