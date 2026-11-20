import { SiteNavItem } from "@pressroom/components";
import type { Collection, SchemaFile, SiteSummary } from "@pressroom/bridge";
import type { Screen } from "./nav";

export interface SidebarProps {
  sites: SiteSummary[];
  siteId: string;
  collections: Collection[];
  files?: SchemaFile[];
  draftCount: number;
  /** Drafts and conflicts per site id, for the site list. */
  counts?: Record<string, { drafts: number; conflicts: number }>;
  screen: Screen;
  onSite(siteId: string): void;
  onGo(screen: Screen): void;
  onAddSite(): void;
}

export function Sidebar(p: SidebarProps) {
  const at = (s: Screen) => JSON.stringify(s) === JSON.stringify(p.screen);
  return (
    <nav className="pr-sidebar" aria-label="Site">
      <h2 className="pr-sidebar-heading">Sites</h2>
      <ul className="pr-sidebar-list pr-sidebar-sites">
        {p.sites.map((s) => (
          <SiteNavItem
            key={s.id} name={s.name} selected={s.id === p.siteId && p.screen.kind !== "home"}
            drafts={s.id === p.siteId ? p.draftCount : p.counts?.[s.id]?.drafts}
            conflicts={p.counts?.[s.id]?.conflicts}
            onPress={() => p.onSite(s.id)}
          />
        ))}
      </ul>
      <div className="pr-sidebar-row">
        <button type="button" onClick={p.onAddSite}>Add site</button>
      </div>
      <ul className="pr-sidebar-list">
        <li>
          <button type="button" aria-current={p.screen.kind === "home" ? "page" : undefined} onClick={() => p.onGo({ kind: "home" })}>
            Home
          </button>
        </li>
        <li>
          <button type="button" aria-current={p.screen.kind === "library" ? "page" : undefined} onClick={() => p.onGo({ kind: "library", siteId: p.siteId })}>
            Library
          </button>
        </li>
      </ul>
      <h2 className="pr-sidebar-heading">Collections</h2>
      <ul className="pr-sidebar-list">
        {p.collections.map((c) => {
          const s: Screen = { kind: "collection", siteId: p.siteId, collection: c.name };
          return (
            <li key={c.name}>
              <button type="button" aria-current={at(s) ? "page" : undefined} onClick={() => p.onGo(s)}>{c.label || c.name}</button>
            </li>
          );
        })}
      </ul>
      {!!p.files?.length && (
        <>
          <h2 className="pr-sidebar-heading">Site files</h2>
          <ul className="pr-sidebar-list">
            {p.files.map((f) => {
              const s: Screen = { kind: "file", siteId: p.siteId, name: f.name };
              return (
                <li key={f.name}>
                  <button type="button" aria-current={at(s) ? "page" : undefined} onClick={() => p.onGo(s)} title={f.path}>{f.label || f.name}</button>
                </li>
              );
            })}
          </ul>
        </>
      )}
      <ul className="pr-sidebar-list">
        <li>
          <button type="button" aria-current={at({ kind: "drafts", siteId: p.siteId }) ? "page" : undefined} onClick={() => p.onGo({ kind: "drafts", siteId: p.siteId })}>
            Drafts ({p.draftCount})
          </button>
        </li>
        <li>
          <button type="button" aria-current={at({ kind: "health", siteId: p.siteId }) ? "page" : undefined} onClick={() => p.onGo({ kind: "health", siteId: p.siteId })}>
            Health
          </button>
        </li>
        <li>
          <button type="button" aria-current={p.screen.kind === "settings" ? "page" : undefined} onClick={() => p.onGo({ kind: "settings", siteId: p.siteId, tab: "git" })}>
            Settings
          </button>
        </li>
      </ul>
    </nav>
  );
}

/** The collapsed sidebar: one tile per site. */
export function SidebarStrip(p: Pick<SidebarProps, "sites" | "siteId" | "counts" | "onSite" | "screen">) {
  return (
    <nav className="pr-sidebar pr-sidebar-strip" aria-label="Sites">
      <ul className="pr-sidebar-list">
        {p.sites.map((s) => (
          <SiteNavItem
            key={s.id} name={s.name} compact selected={s.id === p.siteId && p.screen.kind !== "home"}
            drafts={p.counts?.[s.id]?.drafts} conflicts={p.counts?.[s.id]?.conflicts}
            onPress={() => p.onSite(s.id)}
          />
        ))}
      </ul>
    </nav>
  );
}
