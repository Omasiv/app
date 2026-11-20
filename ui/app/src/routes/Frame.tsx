import { useState } from "react";
import { Outlet } from "react-router";
import { PaletteProvider } from "@pressroom/palette";
import { Header, HeaderSlotsContext, PaletteSources, Sidebar, type Crumb } from "../shell";
import { isAccountTab } from "../settings/settingsTabs";
import { useShell } from "../shell/ShellContext";

/** The window around every Home and site page: sidebar, header, the page, and the leave-unsaved prompt. */
export type FrameMode = "home" | "site";

/** Where you are, as a trail: Home has none; a site starts at the site; an entry is just the way back out. */
function useCrumbs(mode: FrameMode): Crumb[] {
  const c = useShell();
  if (mode === "home" || !c.site) return [];
  const s = c.screen;
  const editing = (s.kind === "entry" || s.kind === "new-entry") && !!c.collection;
  if (editing && c.collection) {
    const col = c.collection;
    return [{ label: col.label || col.name, back: true, onClick: () => c.go({ kind: "collection", siteId: c.siteId, collection: col.name }) }];
  }
  // A collection list is titled by itself, as in the canvas; other pages hang under the site.
  if (s.kind === "collection" || s.kind === "overview" || s.kind === "media" || s.kind === "taxonomies") return [];
  const first = c.collections[0];
  return [{ label: c.site.name, onClick: first ? () => c.go({ kind: "collection", siteId: c.siteId, collection: first.name }) : undefined }];
}

export function Frame({ mode: layout }: { mode: FrameMode }) {
  const c = useShell();
  // Settings has its own sidebar (sections) and no trail: the section is the title.
  const mode: FrameMode | "settings" = c.screen.kind === "settings" && isAccountTab(c.screen.tab) ? "settings" : layout;
  const crumbs = useCrumbs(mode === "settings" ? "home" : mode);
  const [titleSlot, setTitleSlot] = useState<HTMLElement | null>(null);
  const [infoSlot, setInfoSlot] = useState<HTMLElement | null>(null);
  const [actionsSlot, setActionsSlot] = useState<HTMLElement | null>(null);
  const { nav, dispatch } = c;
  return (
    <PaletteProvider scope={c.site?.name}>
      <PaletteSources bridge={c.bridge} sites={c.sites} siteId={c.siteId} collections={c.collections} syncedAt={c.syncedAt} go={c.go} selectSite={c.selectSite} />
      <div className={`pr-app${c.sidebarShown ? "" : " pr-collapsed"}`}>
        <Sidebar
          mode={mode} accounts={c.accounts} collapsed={!c.sidebarShown}
          sites={c.sites} siteId={c.siteId} collections={c.collections} files={c.files} draftCount={c.draftCount} counts={c.counts}
          entryCounts={c.entryCounts} healthIssues={c.counts[c.siteId]?.health} account={c.accounts[0]} screen={c.screen}
          onSite={(id) => {
            // Same as opening a site from Home: the selected site has no change to react to, so land in it.
            if (id === c.siteId) void c.refreshSite(id, true);
            else c.selectSite(id);
          }}
          onGo={c.go}
          onAddSite={() => c.go({ kind: "onboarding", step: "add-site" })}
          onToggle={c.toggleSidebar}
        />
        <div className="pr-pane">
          <Header
            crumbs={crumbs}
            titleRef={setTitleSlot} infoRef={setInfoSlot} actionsRef={setActionsSlot}
          />
          <HeaderSlotsContext.Provider value={{ title: titleSlot, info: infoSlot, actions: actionsSlot }}>
            <main className={`pr-main${c.editing ? " pr-main-editor" : ""}`}>
              {c.error && <p role="alert" className="pr-error">{c.error}</p>}
              <Outlet />
              {(nav.pending || c.pendingSite) && (
                <div role="alertdialog" aria-labelledby="pr-leave-title" className="pr-dialog">
                  <p id="pr-leave-title">Discard unsaved changes?</p>
                  <button
                    type="button"
                    onClick={() => {
                      c.setPendingSite("");
                      dispatch({ type: "cancelLeave" });
                    }}
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    className="pr-danger"
                    onClick={() => {
                      if (c.pendingSite) {
                        const id = c.pendingSite;
                        c.setPendingSite("");
                        dispatch({ type: "setDirty", dirty: false });
                        c.setSiteId(id);
                      } else dispatch({ type: "confirmLeave" });
                    }}
                  >
                    Discard
                  </button>
                </div>
              )}
            </main>
          </HeaderSlotsContext.Provider>
          {c.status && <span role="status" className="pr-fab-status pr-sync-status">{c.status}</span>}
        </div>
      </div>
    </PaletteProvider>
  );
}
