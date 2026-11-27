import { useMemo, useState } from "react";
import type { Bridge, Collection, SiteSummary } from "@pressroom/bridge";
import {
  usePalette,
  usePaletteSource,
  type PaletteItem,
  type PaletteSource,
} from "@pressroom/palette";
import { globalSearchSources } from "../activity";
import type { Screen } from "./nav";
import { CapturePanel, type CaptureDraft, LibraryCaptureGate } from "../notes/CapturePanel";
import { useScratchpadCapture } from "../notes/scratchpadCapture";
import { libraryChanged } from "../library/changed";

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
  const [captureDraft, setCaptureDraft] = useState<CaptureDraft | null>(null);
  const [captureSaving, setCaptureSaving] = useState(false);
  const [captureError, setCaptureError] = useState("");
  const { append } = useScratchpadCapture();
  const palette = usePalette();
  const places = useMemo<PaletteSource>(
    () => ({
      id: "goto",
      title: "Go to",
      emptyQuery: true,
      items: [
        {
          id: "library",
          title: "Library",
          runImmediately: true,
          run: () => go({ kind: "library" }),
        },
        {
          id: "library-notes",
          title: "Library Notes",
          runImmediately: true,
          run: () => go({ kind: "library-notes" }),
        },
        {
          id: "library-scratchpad",
          title: "Library Scratchpad",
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
    [siteId, go],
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
  const capture = useMemo<PaletteSource>(() => {
    const panelFor = (initial: CaptureDraft) => ({
      id: `library.capture.${initial.mode}`,
      title: initial.mode === "note" ? "Create a note" : "Write to Scratchpad",
      content: (
        <LibraryCaptureGate bridge={bridge}>
          <CapturePanel
            initial={initial}
            onChange={(draft) => {
              setCaptureDraft(draft);
              setCaptureError("");
            }}
            errorMessage={captureError}
            onError={setCaptureError}
            saving={captureSaving}
            onDismiss={palette.close}
            onDiscard={() => {
              setCaptureDraft(null);
              setCaptureError("");
              palette.close();
            }}
            onSave={async (draft) => {
              setCaptureSaving(true);
              setCaptureError("");
              try {
                if (draft.mode === "note") {
                  await bridge.createNote({
                    title: draft.title.trim() || "Untitled note",
                    body: draft.body,
                  });
                } else {
                  await append(draft.body);
                }
                libraryChanged();
                setCaptureError("");
                setCaptureDraft((current) =>
                  current &&
                  current.mode === draft.mode &&
                  current.title === draft.title &&
                  current.body === draft.body
                    ? null
                    : current,
                );
                palette.close();
              } finally {
                setCaptureSaving(false);
              }
            }}
          />
        </LibraryCaptureGate>
      ),
    });
    const panelItem = (id: string, title: string, initial: CaptureDraft): PaletteItem => ({
      id,
      title,
      keepOpen: true,
      panel: panelFor(initial),
      run: () => {},
    });
    const items: PaletteItem[] = captureDraft
      ? [
          panelItem("capture-resume", "Resume capture draft", captureDraft),
          {
            id: "capture-discard",
            title: "Discard capture draft",
            run: () => setCaptureDraft(null),
          },
        ]
      : [
          panelItem("capture-note", "Create note", { mode: "note", title: "", body: "" }),
          panelItem("capture-scratchpad", "Write to Scratchpad", {
            mode: "scratchpad",
            title: "",
            body: "",
          }),
        ];
    return { id: "library-capture", title: "Capture", emptyQuery: true, items };
  }, [append, bridge, captureDraft, captureError, captureSaving, palette.close]);
  usePaletteSource(global[0]);
  usePaletteSource(global[1]);
  usePaletteSource(notes);
  usePaletteSource(places);
  usePaletteSource(siteList);
  usePaletteSource(capture);
  return null;
}
