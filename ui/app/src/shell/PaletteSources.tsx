import { lazy, Suspense, useMemo } from "react";
import { LoadingLine } from "../loading";

// The capture panel carries the markdown editor: it loads when a capture is opened, not at startup.
const CapturePanel = lazy(() =>
  import("../notes/CapturePanel").then((m) => ({ default: m.CapturePanel })),
);
import { formatKeys, useCommands, usePlatform } from "@omasiv/commands";
import type { Bridge, Collection, SiteSummary } from "@omasiv/bridge";
import {
  usePalette,
  usePaletteSource,
  type PaletteItem,
  type PaletteSource,
} from "@omasiv/palette";
import { globalSearchSources } from "../activity";
import type { Screen } from "./nav";
import type { CaptureDraft } from "../notes/CapturePanel";
import { LibraryCaptureGate } from "../notes/LibraryCaptureGate";
import { useCaptureSession } from "../notes/captureSession";
import { useScratchpadCapture } from "../notes/scratchpadCapture";
import { libraryChanged } from "../library/changed";

/** Shortcuts and alternative names for the Library's actions; one table feeds the keys and the palette rows. */
const LIBRARY_ACTIONS = {
  note: {
    keys: "$mod+Shift+n",
    aliases: ["new note", "add note", "note", "capture note", "quick note", "create a note"],
  },
  scratchpad: {
    keys: "$mod+Shift+j",
    aliases: ["new scratchpad", "scratchpad", "scratch pad", "new scratch pad", "jot", "jot down"],
  },
  library: { keys: "$mod+Shift+y", aliases: ["open library", "saved", "saved items"] },
  notes: { keys: "$mod+Shift+o", aliases: ["notes", "open notes", "all notes", "my notes"] },
  pad: { keys: "$mod+Shift+u", aliases: ["scratchpad", "scratch pad", "open scratchpad"] },
} as const;

export interface PaletteSourcesProps {
  bridge: Bridge;
  sites: SiteSummary[];
  siteId: string;
  collections: Collection[];
  /** Bumped after each sync, so entry titles are read again. */
  syncedAt: number;
  go(screen: Screen): void;
  selectSite(id: string): void;
}

/** The app's palette groups: entries of the current site, places, sites. */
export function PaletteSources({ bridge, sites, siteId, go, selectSite }: PaletteSourcesProps) {
  const captureSession = useCaptureSession();
  const { append } = useScratchpadCapture();
  const palette = usePalette();
  const platform = usePlatform();
  const shown = (keys: string) => formatKeys(keys, platform);
  const places = useMemo<PaletteSource>(
    () => ({
      id: "goto",
      title: "Go to",
      emptyQuery: true,
      items: [
        {
          id: "library",
          title: "Library",
          keys: shown(LIBRARY_ACTIONS.library.keys),
          aliases: [...LIBRARY_ACTIONS.library.aliases],
          runImmediately: true,
          run: () => go({ kind: "library" }),
        },
        {
          id: "library-notes",
          title: "Library Notes",
          keys: shown(LIBRARY_ACTIONS.notes.keys),
          aliases: [...LIBRARY_ACTIONS.notes.aliases],
          runImmediately: true,
          run: () => go({ kind: "library-notes" }),
        },
        {
          id: "library-scratchpad",
          title: "Library Scratchpad",
          keys: shown(LIBRARY_ACTIONS.pad.keys),
          aliases: [...LIBRARY_ACTIONS.pad.aliases],
          runImmediately: true,
          run: () => go({ kind: "library-scratchpad" }),
        },
        { id: "reader", title: "Reader", runImmediately: true, run: () => go({ kind: "reader" }) },
        {
          id: "explore",
          title: "Explore feeds",
          runImmediately: true,
          run: () => go({ kind: "explore" }),
        },
        ...(siteId
          ? [
              {
                id: "drafts",
                title: "Drafts",
                runImmediately: true,
                run: () => go({ kind: "drafts", siteId }),
              },
              {
                id: "health",
                title: "Health",
                runImmediately: true,
                run: () => go({ kind: "health", siteId }),
              },
              {
                id: "deploys",
                title: "Deploys",
                runImmediately: true,
                run: () => go({ kind: "deploys", siteId }),
              },
              {
                id: "settings",
                title: "Settings",
                runImmediately: true,
                run: () => go({ kind: "settings", siteId, tab: "general" }),
              },
            ]
          : []),
      ],
    }),
    [siteId, go, platform],
  );
  const siteList = useMemo<PaletteSource>(
    () => ({
      id: "sites",
      title: "Sites",
      prefix: "@",
      emptyQuery: true,
      limit: 8,
      items: sites.map((s) => ({
        id: s.id,
        title: s.name,
        subtitle: s.id === siteId ? "Current site" : s.host,
        runImmediately: true,
        run: () => selectSite(s.id),
      })),
    }),
    [sites, siteId, selectSite],
  );

  const global = useMemo(
    () =>
      globalSearchSources(bridge, {
        openEntry: (id, ref) => go({ kind: "entry", siteId: id, ref }),
        openSite: selectSite,
        openTag: (id, collection, field, value) =>
          go({ kind: "collection", siteId: id, collection, term: { field, value } }),
      }),
    [bridge, go, selectSite],
  );
  const notes = useMemo<PaletteSource>(
    () => ({
      id: "library-notes-search",
      title: "Library notes",
      limit: 8,
      ranked: true,
      items: async (query) => {
        if (!query.trim()) return [];
        const result = await bridge.listNotes();
        const found = await Promise.all(
          result.notes.map(async (summary) => {
            const note = await bridge.getNote(summary.id);
            const searchable =
              `${note.title}\n${note.body}\n${note.tags.join(" ")}`.toLocaleLowerCase();
            const matches = query
              .toLocaleLowerCase()
              .split(/\s+/)
              .every((term) => searchable.includes(term));
            return {
              id: `note:${note.id}`,
              title: note.title,
              subtitle: note.body,
              runImmediately: true,
              status: !matches,
              run: () => go({ kind: "library-notes", noteId: note.id }),
            };
          }),
        );
        return found.filter((item) => item.status !== true);
      },
    }),
    [bridge, go],
  );
  const capture = useMemo(() => {
    const panelFor = (initial: CaptureDraft) => ({
      id: `library.capture.${initial.mode}`,
      title: initial.mode === "note" ? "Create a note" : "Write to Scratchpad",
      content: (
        <LibraryCaptureGate bridge={bridge}>
          <Suspense fallback={<LoadingLine />}>
            <CapturePanel
              initial={initial}
              onChange={captureSession.change}
              errorMessage={captureSession.error}
              onError={captureSession.setError}
              saving={captureSession.saving}
              onDismiss={palette.close}
              onDiscard={() => {
                if (captureSession.discard()) palette.close();
              }}
              onSave={async (draft) => {
                await captureSession.save(draft, async () => {
                  if (draft.mode === "note") {
                    await bridge.createNote({
                      title: draft.title.trim() || "Untitled note",
                      body: draft.body,
                    });
                  } else {
                    await append(draft.body);
                  }
                  libraryChanged();
                });
                palette.close();
              }}
            />
          </Suspense>
        </LibraryCaptureGate>
      ),
    });
    const panelItem = (
      id: string,
      title: string,
      initial: CaptureDraft,
      extra: Pick<PaletteItem, "keys" | "aliases"> = {},
    ): PaletteItem => ({
      id,
      title,
      ...extra,
      keepOpen: true,
      panel: panelFor(initial),
      run: () => {},
    });
    const items: PaletteItem[] = captureSession.draft
      ? [
          panelItem("capture-resume", "Resume capture draft", captureSession.draft, {
            aliases: ["resume note", "continue note", "continue capture", "resume scratchpad"],
          }),
          ...(!captureSession.saving
            ? [
                {
                  id: "capture-discard",
                  title: "Discard capture draft",
                  aliases: ["delete draft", "cancel capture", "discard note", "clear draft"],
                  run: () => {
                    captureSession.discard();
                  },
                },
              ]
            : []),
        ]
      : [
          panelItem(
            "capture-note",
            "Create note",
            { mode: "note", title: "", body: "" },
            { keys: shown(LIBRARY_ACTIONS.note.keys), aliases: [...LIBRARY_ACTIONS.note.aliases] },
          ),
          panelItem(
            "capture-scratchpad",
            "Write to Scratchpad",
            { mode: "scratchpad", title: "", body: "" },
            {
              keys: shown(LIBRARY_ACTIONS.scratchpad.keys),
              aliases: [...LIBRARY_ACTIONS.scratchpad.aliases],
            },
          ),
        ];
    // The shortcuts open the same panel (or the draft already in progress) from anywhere.
    const start = (mode: CaptureDraft["mode"]) =>
      palette.openPanel(panelFor(captureSession.draft ?? { mode, title: "", body: "" }));
    return {
      source: { id: "library-capture", title: "Capture", emptyQuery: true, items } as PaletteSource,
      start,
    };
  }, [append, bridge, captureSession, palette.close, palette.openPanel, shown]);
  useCommands([
    {
      id: "library.capture.note",
      title: "Create note",
      keys: LIBRARY_ACTIONS.note.keys,
      group: "Library",
      palette: false,
      allowInInputs: true,
      run: () => capture.start("note"),
    },
    {
      id: "library.capture.scratchpad",
      title: "Write to Scratchpad",
      keys: LIBRARY_ACTIONS.scratchpad.keys,
      group: "Library",
      palette: false,
      allowInInputs: true,
      run: () => capture.start("scratchpad"),
    },
    {
      id: "library.go.library",
      title: "Library",
      keys: LIBRARY_ACTIONS.library.keys,
      group: "Navigation",
      palette: false,
      allowInInputs: true,
      run: () => go({ kind: "library" }),
    },
    {
      id: "library.go.notes",
      title: "Library Notes",
      keys: LIBRARY_ACTIONS.notes.keys,
      group: "Navigation",
      palette: false,
      allowInInputs: true,
      run: () => go({ kind: "library-notes" }),
    },
    {
      id: "library.go.scratchpad",
      title: "Library Scratchpad",
      keys: LIBRARY_ACTIONS.pad.keys,
      group: "Navigation",
      palette: false,
      allowInInputs: true,
      run: () => go({ kind: "library-scratchpad" }),
    },
    {
      id: "library.new-map",
      title: "New map",
      group: "Library",
      aliases: ["create map", "add map"],
      run: () => go({ kind: "library-maps", create: true }),
    },
  ]);
  usePaletteSource(global[0]);
  usePaletteSource(global[1]);
  usePaletteSource(notes);
  usePaletteSource(places);
  usePaletteSource(siteList);
  usePaletteSource(capture.source);
  return null;
}
