import type { Collection, SchemaFile, SiteSummary } from "@pressroom/bridge";
import type { Screen } from "./nav";

export interface SidebarProps {
  sites: SiteSummary[];
  siteId: string;
  collections: Collection[];
  files?: SchemaFile[];
  draftCount: number;
  screen: Screen;
  onSite(siteId: string): void;
  onGo(screen: Screen): void;
  onAddSite(): void;
}

export function Sidebar(p: SidebarProps) {
  const site = p.sites.find((s) => s.id === p.siteId);
  const at = (s: Screen) => JSON.stringify(s) === JSON.stringify(p.screen);
  return (
    <nav className="pr-sidebar" aria-label="Site">
      {site && (
        <div className="pr-sidebar-site">
          <span className="pr-site-tile" aria-hidden="true">{site.name.slice(0, 2)}</span>
          {p.sites.length <= 1 && <span className="pr-site-name">{site.name}</span>}
        </div>
      )}
      {p.sites.length > 1 ? (
        <label className="pr-field">
          <span className="pr-visually-hidden">Site</span>
          <select value={p.siteId} onChange={(e) => p.onSite(e.target.value)}>
            {p.sites.map((s) => (
              <option key={s.id} value={s.id}>{s.name}</option>
            ))}
          </select>
        </label>
      ) : null}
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
