import type { ReactNode, Ref } from "react";
import { usePalette } from "@pressroom/palette";
import { ThemeSwitch } from "./ThemeSwitch";

export interface Crumb {
  label: string;
  onClick?(): void;
  /** Shown with a leading ‹: this crumb is the way back out of the page. */
  back?: boolean;
}

export interface HeaderProps {
  canBack: boolean;
  canForward: boolean;
  onBack(): void;
  onForward(): void;
  sidebarOpen: boolean;
  onToggleSidebar(): void;
  onFullscreen(): void;
  /** Crumbs before the page title, e.g. the site and the collection. */
  crumbs: Crumb[];
  syncing: boolean;
  onSync(): void;
  /** Sync status, e.g. "Synced". */
  status?: ReactNode;
  titleRef: Ref<HTMLSpanElement>;
  infoRef: Ref<HTMLDivElement>;
  actionsRef: Ref<HTMLDivElement>;
}

/** The bar above the main pane: navigation, window controls, where you are and what you can do. */
export function Header(p: HeaderProps) {
  const palette = usePalette();
  return (
    <header className="pr-header">
      <div className="pr-header-group pr-header-nav pr-no-drag">
        <button type="button" className="pr-icon" aria-expanded={p.sidebarOpen} aria-label={p.sidebarOpen ? "Hide sidebar" : "Show sidebar"} title={p.sidebarOpen ? "Hide sidebar (⌘\\)" : "Show sidebar (⌘\\)"} onClick={p.onToggleSidebar}>
          <svg viewBox="0 0 16 16" aria-hidden="true"><rect x="1.5" y="2.5" width="13" height="11" rx="2" fill="none" stroke="currentColor" /><line x1="6" y1="2.5" x2="6" y2="13.5" stroke="currentColor" /></svg>
        </button>
        <button type="button" className="pr-icon" aria-label="Back" title="Back (⌘[)" disabled={!p.canBack} onClick={p.onBack}>
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M10 3 5 8l5 5" fill="none" stroke="currentColor" strokeWidth="1.5" /></svg>
        </button>
        <button type="button" className="pr-icon" aria-label="Forward" title="Forward (⌘])" disabled={!p.canForward} onClick={p.onForward}>
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="m6 3 5 5-5 5" fill="none" stroke="currentColor" strokeWidth="1.5" /></svg>
        </button>
      </div>
      <div className="pr-header-where">
      <nav className="pr-crumbs" aria-label="Breadcrumb">
        {p.crumbs.map((c, i) => (
          <span key={i} className="pr-crumb">
            {c.onClick ? <button type="button" className="pr-no-drag" onClick={c.onClick}>{c.back && <span aria-hidden="true">‹ </span>}{c.label}</button> : <span>{c.label}</span>}
            <span aria-hidden="true" className="pr-crumb-sep">›</span>
          </span>
        ))}
        <span ref={p.titleRef} className="pr-crumb-title" />
      </nav>
      <div ref={p.infoRef} className="pr-header-info" />
      </div>
      <span className="pr-spacer" />
      <button type="button" className="pr-search pr-no-drag" aria-label="Search" title="Search or run a command (⌘K)" onClick={() => palette.open()}>
        <svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" /><path d="m10.5 10.5 3 3" stroke="currentColor" /></svg>
        <span>Search</span><kbd aria-hidden="true">⌘K</kbd>
      </button>
      <span className="pr-spacer" />
      {p.status && <span role="status" className="pr-header-status">{p.status}</span>}
      <div ref={p.actionsRef} className="pr-header-group pr-header-actions pr-no-drag" />
      <div className="pr-header-group pr-header-tools pr-no-drag">
        <ThemeSwitch />
        <button type="button" onClick={p.onSync} disabled={p.syncing}>{p.syncing ? "Syncing…" : "Sync"}</button>
        <button type="button" className="pr-icon" aria-label="Full screen" title="Enter or leave full screen" onClick={p.onFullscreen}>
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M2 6V2h4M10 2h4v4M14 10v4h-4M6 14H2v-4" fill="none" stroke="currentColor" strokeWidth="1.5" /></svg>
        </button>
      </div>
    </header>
  );
}
