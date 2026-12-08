import { Notice, RefreshIcon } from "@omasiv/components";
import { Suspense, useEffect, useState } from "react";
import { useAddSite } from "../onboarding";
import { LoadingLine } from "../loading";
import { Outlet } from "react-router";
import { createPortal } from "react-dom";
import { PaletteProvider } from "@omasiv/palette";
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
import { FloatingPlayer } from "../reader/FloatingPlayer";
import { FeedActionHost } from "../reader/feedActions";
import { FEED_READ, onPlayed } from "../reader/audioSession";
import { useShell } from "../shell/ShellContext";
import { useCommands } from "@omasiv/commands";
import { HeldDialog, HeldPill, useHeld } from "../held";
import { LocalDock } from "../local";
import { useOnline } from "../sync/useOnline";
import { ScratchpadCaptureProvider } from "../notes/scratchpadCapture";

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
  // A local site has nothing to sync or push: the dock says where its folder is.
  const localSite =
    mode === "site" ? c.sites.find((x) => x.id === c.siteId && x.kind === "local") : undefined;
  const writing =
    (c.screen.kind === "library-notes" && !!c.screen.noteId) ||
    c.screen.kind === "library-scratchpad";
  const [titleSlot, setTitleSlot] = useState<HTMLElement | null>(null);
  const [infoSlot, setInfoSlot] = useState<HTMLElement | null>(null);
  const [actionsSlot, setActionsSlot] = useState<HTMLElement | null>(null);
  const { nav, dispatch } = c;
  // New entry: in the collection you are in, else the site's first; one per collection too, for
  // a site with several.
  const canWrite = mode === "site" && !!c.siteId && c.schemaSite === c.siteId;
  const newIn = (name: string) => () =>
    c.go({ kind: "new-entry", siteId: c.siteId, collection: name });
  const target = c.collection ?? c.collections[0];
  // The sidebar's dock holds Push changes; with the sidebar hidden (a narrow window, the editor,
  // or folded by choice) the same pill rides in the header actions instead, never in both.
  const heldSite = mode === "site" && !!c.siteId && !localSite;
  const heldInHeader = heldSite && !c.sidebarShown && !!actionsSlot;
  useCommands([
    {
      id: "entry.new",
      title: "New entry",
      keys: "$mod+n",
      group: "Edit",
      aliases: ["create entry", "add entry", "new post", "new page", "write"],
      enabled: canWrite && !!target,
      run: () => target && newIn(target.name)(),
    },
    ...(canWrite && c.collections.length > 1
      ? c.collections.map((col) => ({
          id: `entry.new.${col.name}`,
          title: `New entry in ${col.label || col.name}`,
          group: "Edit",
          palette: true,
          run: newIn(col.name),
        }))
      : []),
  ]);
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
  // Listening to an episode through (90% or the end) marks its post read, wherever you are.
  useEffect(
    () =>
      onPlayed((t) => {
        void c.bridge.markFeedItem(t.sourceId, t.itemId, true).then(
          () => window.dispatchEvent(new CustomEvent(FEED_READ, { detail: t })),
          () => {},
        );
      }),
    [c.bridge],
  );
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
          <ScratchpadCaptureProvider bridge={c.bridge}>
            <QuickSave bridge={c.bridge} onOpen={(id) => c.go({ kind: "library", item: id })} />
            <FeedActionHost bridge={c.bridge} />
            <FloatingPlayer
              onOpen={(source, item) => c.go({ kind: "reader", source, item, all: true })}
            />
            <PaletteSources
              bridge={c.bridge}
              sites={c.sites}
              siteId={c.siteId}
              collections={c.collections}
              syncedAt={c.syncedAt}
              go={c.go}
              selectSite={c.selectSite}
            />
            <div
              className={`pr-app${c.sidebarShown ? "" : " pr-collapsed"}${c.reading ? " pr-reading" : ""}`}
            >
              {/* Across the top of the window, over the sidebar and the work area. */}
              <Header
                crumbs={crumbs}
                titleRef={setTitleSlot}
                infoRef={setInfoSlot}
                actionsRef={setActionsSlot}
                sidebarShown={c.sidebarShown}
                onToggleSidebar={c.toggleSidebar}
              />
              {heldInHeader &&
                createPortal(<HeldControls status={c.status} pillOnly />, actionsSlot!)}
              <Sidebar
                bridge={c.bridge}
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
                status={
                  localSite ? (
                    <LocalDock site={localSite} />
                  ) : (
                    <SyncDock status={c.status} held={heldSite && !heldInHeader} />
                  )
                }
              />
              <div className="pr-pane">
                <HeaderSlotsContext.Provider
                  value={{ title: titleSlot, info: infoSlot, actions: actionsSlot }}
                >
                  <main className={`pr-main${c.editing || writing ? " pr-main-editor" : ""}`}>
                    {c.error && <Notice kind="error">{c.error}</Notice>}
                    <Suspense fallback={<LoadingLine />}>
                      <Outlet />
                    </Suspense>
                  </main>
                </HeaderSlotsContext.Provider>
              </div>
            </div>
          </ScratchpadCaptureProvider>
        </PaletteProvider>
      </ReaderSourcesProvider>
    </LibraryCountsProvider>
  );
}

/** The site's Push changes pill and dialog (ADR 0062), and the palette command that opens it. */
/**
 * The sidebar's status line: online or not, then ↑N changes waiting to push (a site only) or the
 * sync status.
 */
function SyncDock({ status, held }: { status: string; held: boolean }) {
  const online = useOnline();
  return (
    <>
      {/* Being online is the normal case: only being offline is worth a line. */}
      {!online && (
        <span className="pr-dock-net" title="Offline">
          <span className="pr-bad-dot" aria-hidden="true" />
          <span className="pr-dock-text">Offline</span>
        </span>
      )}
      {held ? (
        <HeldControls status={status} />
      ) : (
        status && (
          <span role="status" className="pr-sync-status" title={status}>
            <SyncIcon />
            <span className="pr-dock-text">{status}</span>
          </span>
        )
      )}
    </>
  );
}

function SyncIcon() {
  return <RefreshIcon size={12} strokeWidth={2} className="pr-sync-ic" />;
}

function HeldControls({ status, pillOnly }: { status: string; pillOnly?: boolean }) {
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
      {held.count > 0 ? (
        // Changes wait on this device: say so where the sync status goes, not "Synced".
        <HeldPill count={held.count} status={status} onOpen={() => setOpen(true)} />
      ) : (
        !pillOnly &&
        status && (
          <span role="status" className="pr-sync-status" title={status}>
            <SyncIcon />
            <span className="pr-dock-text">{status}</span>
          </span>
        )
      )}
      {open && <HeldDialog held={held} onClose={() => setOpen(false)} />}
    </>
  );
}
