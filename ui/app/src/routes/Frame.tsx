import { useState } from "react";
import { Outlet } from "react-router";
import { PaletteProvider } from "@pressroom/palette";
import { Header, HeaderSlotsContext, PaletteSources, Sidebar } from "../shell";
import { useShell } from "../shell/ShellContext";

/** The window around every Home and site page: sidebar, header, the page, and the leave-unsaved prompt. */
export function Frame() {
  const c = useShell();
  const [titleSlot, setTitleSlot] = useState<HTMLElement | null>(null);
  const [infoSlot, setInfoSlot] = useState<HTMLElement | null>(null);
  const [actionsSlot, setActionsSlot] = useState<HTMLElement | null>(null);
  const { nav, dispatch } = c;
  return (
    <PaletteProvider scope={c.site?.name}>
      <PaletteSources bridge={c.bridge} sites={c.sites} siteId={c.siteId} collections={c.collections} syncedAt={c.syncedAt} go={c.go} selectSite={c.selectSite} />
      <div className={`pr-app${c.sidebarShown ? "" : " pr-collapsed"}`}>
        <Sidebar
          collapsed={!c.sidebarShown}
          sites={c.sites} siteId={c.siteId} collections={c.collections} files={c.files} draftCount={c.draftCount} counts={c.counts}
          entryCounts={c.entryCounts} healthIssues={c.counts[c.siteId]?.health} account={c.accounts[0]} screen={c.screen}
          onSite={(id) => {
            // Same as opening a site from Home: the selected site has no change to react to, so land in it.
            if (id === c.siteId) void c.refreshSite(id, true);
            else c.selectSite(id);
          }}
          onGo={c.go}
          onAddSite={() => c.go({ kind: "onboarding", step: "add-site" })}
        />
        <div className="pr-pane">
          <Header
            canBack={nav.canBack} canForward={nav.canForward}
            onBack={() => dispatch({ type: "back" })} onForward={() => dispatch({ type: "forward" })}
            sidebarOpen={c.sidebarShown} onToggleSidebar={c.toggleSidebar}
            onFullscreen={() => void c.bridge.toggleFullscreen().catch(() => {})}
            crumbs={c.crumbs} syncing={c.syncing} onSync={c.sync} status={c.status}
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
        </div>
      </div>
    </PaletteProvider>
  );
}
