import { useEffect, useState } from "react";
import { useAddSite } from "../onboarding";
import { Outlet } from "react-router";
import { PaletteProvider } from "@pressroom/palette";
import {
  Header,
  HeaderSlotsContext,
  PaletteSources,
  Sidebar,
  useDirty,
  type Crumb,
} from "../shell";
import { isAccountTab } from "../settings/settingsTabs";
import { LibraryCountsProvider } from "../library/counts";
import { QuickSave } from "../library/QuickSave";
import { ReaderSourcesProvider } from "../reader/sources";
import { useShell } from "../shell/ShellContext";
import { useCommands } from "@pressroom/commands";
import { HeldDialog, HeldPill, useHeld } from "../held";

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
    return [
      {
        label: col.label || col.name,
        back: true,
        onClick: () => c.go({ kind: "collection", siteId: c.siteId, collection: col.name }),
      },
    ];
  }
  // Every other page is titled by itself; the site is already in the sidebar.
  return [];
}

export function Frame({ mode: layout }: { mode: FrameMode }) {
  const c = useShell();
  const addSite = useAddSite();
  // Settings has its own sidebar (sections) and no trail: the section is the title.
  const mode: FrameMode | "settings" =
    c.screen.kind === "settings" && isAccountTab(c.screen.tab) ? "settings" : layout;
  const crumbs = useCrumbs(mode === "settings" ? "home" : mode);
  const [titleSlot, setTitleSlot] = useState<HTMLElement | null>(null);
  const [infoSlot, setInfoSlot] = useState<HTMLElement | null>(null);
  const [actionsSlot, setActionsSlot] = useState<HTMLElement | null>(null);
  const { nav, dispatch } = c;
  // A move away from unsaved work waits for the shared dialog: Save draft, Discard or Cancel.
  const { confirmIfDirty } = useDirty();
  useEffect(() => {
    if (nav.pending)
      confirmIfDirty(
        () => dispatch({ type: "confirmLeave" }),
        "Leave this screen",
        () => dispatch({ type: "cancelLeave" }),
      );
  }, [nav.pending]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    const id = c.pendingSite;
    if (!id) return;
    confirmIfDirty(
      () => {
        c.setPendingSite("");
        dispatch({ type: "setDirty", dirty: false });
        c.setSiteId(id);
      },
      "Switch site",
      () => c.setPendingSite(""),
    );
  }, [c.pendingSite]); // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <LibraryCountsProvider>
      <ReaderSourcesProvider>
        <PaletteProvider scope={c.site?.name}>
          <QuickSave bridge={c.bridge} />
          <PaletteSources
            bridge={c.bridge}
            sites={c.sites}
            siteId={c.siteId}
            collections={c.collections}
            syncedAt={c.syncedAt}
            go={c.go}
            selectSite={c.selectSite}
          />
          <div className={`pr-app${c.sidebarShown ? "" : " pr-collapsed"}`}>
            <Sidebar
              mode={mode}
              accounts={c.accounts}
              collapsed={!c.sidebarShown}
              sites={c.sites}
              siteId={c.siteId}
              collections={c.collections}
              files={c.files}
              draftCount={c.draftCount}
              counts={c.counts}
              entryCounts={c.entryCounts}
              healthIssues={c.counts[c.siteId]?.health}
              account={c.accounts[0]}
              screen={c.screen}
              onSite={(id) => {
                // Same as opening a site from Home: the selected site has no change to react to, so land in it.
                if (id === c.siteId) void c.refreshSite(id, true);
                else c.selectSite(id);
              }}
              onGo={c.go}
              onAddSite={() => addSite?.open()}
              onToggle={c.toggleSidebar}
            />
            <div className="pr-pane">
              <Header
                crumbs={crumbs}
                titleRef={setTitleSlot}
                infoRef={setInfoSlot}
                actionsRef={setActionsSlot}
              />
              <HeaderSlotsContext.Provider
                value={{ title: titleSlot, info: infoSlot, actions: actionsSlot }}
              >
                <main className={`pr-main${c.editing ? " pr-main-editor" : ""}`}>
                  {c.error && (
                    <p role="alert" className="pr-error">
                      {c.error}
                    </p>
                  )}
                  <Outlet />
                </main>
              </HeaderSlotsContext.Provider>
              {mode === "site" && c.siteId && <HeldControls />}
              {c.status && (
                <span role="status" className="pr-fab-status pr-sync-status">
                  {c.status}
                </span>
              )}
            </div>
          </div>
        </PaletteProvider>
      </ReaderSourcesProvider>
    </LibraryCountsProvider>
  );
}

/** The site's Push changes pill and dialog (ADR 0062), and the palette command that opens it. */
function HeldControls() {
  const c = useShell();
  const held = useHeld(c.bridge, c.siteId);
  const [open, setOpen] = useState(false);
  useCommands([
    {
      id: "push-held",
      title: "Push changes",
      group: "Sync",
      run: () => setOpen(true),
    },
  ]);
  return (
    <>
      <span className="pr-held-fab">
        <HeldPill count={held.count} onOpen={() => setOpen(true)} />
      </span>
      {open && <HeldDialog held={held} onClose={() => setOpen(false)} />}
    </>
  );
}
