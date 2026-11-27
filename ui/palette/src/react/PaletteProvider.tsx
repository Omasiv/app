import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
  type ReactNode,
} from "react";
import { formatKeys, useCommandList, useCommands, usePlatform } from "@pressroom/commands";
import type { PaletteItem, PalettePanel, PaletteSource } from "../search";
import { Palette } from "../view";
import { createSourceStore, type SourceStore } from "./sources";
import { useResults } from "./useResults";

export const OPEN_ID = "palette.open";

interface Ctx {
  store: SourceStore;
  open(query?: string): void;
  /** Open the palette straight onto an inline panel (e.g. a capture form). */
  openPanel(panel: PalettePanel): void;
  close(): void;
  isOpen: boolean;
}
const PaletteCtx = createContext<Ctx | null>(null);

function usePaletteCtx(hook: string): Ctx {
  const v = useContext(PaletteCtx);
  if (!v) throw new Error(`${hook} needs a PaletteProvider`);
  return v;
}

/** Open or close the palette from code. */
export function usePalette(): Pick<Ctx, "open" | "openPanel" | "close" | "isOpen"> {
  const { open, openPanel, close, isOpen } = usePaletteCtx("usePalette");
  return { open, openPanel, close, isOpen };
}

/** Adds a result group while the calling component is mounted (later-rendered contexts win an id). */
export function usePaletteSource(source: PaletteSource): void {
  const { store } = usePaletteCtx("usePaletteSource");
  const [rank] = useState(() => store.nextRank());
  const [key] = useState(() => store.nextRank());
  useEffect(() => store.set(key, rank, source), [store, key, rank, source]);
  useEffect(() => () => store.remove(key), [store, key]);
}

export interface PaletteProviderProps {
  children: ReactNode;
  /** Shown in the input, e.g. the current site. */
  scope?: ReactNode;
}

/** Holds the palette's sources and opens it with $mod+k. Inside CommandProvider and ThemeProvider. */
export function PaletteProvider({ children, scope }: PaletteProviderProps) {
  const [store] = useState(createSourceStore);
  const [isOpen, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [panelState, setPanel] = useState<{ id: string; fallback: PalettePanel } | null>(null);
  // What had focus when the palette opened: sources tied to it (the editor's formats) lead.
  const [opener, setOpener] = useState<Element | null>(null);
  const pending = useRef<PaletteItem | null>(null);
  const restoreFocusOnClose = useRef(true);
  const platform = usePlatform();

  useCommands([
    {
      id: OPEN_ID,
      title: "Open command palette",
      keys: "$mod+k",
      group: "General",
      allowInInputs: true,
      // The same keys close it again (they work from its own search field).
      run: () => (ctx.isOpen ? ctx.close() : ctx.open()),
    },
  ]);

  // Commands become the Actions source, with their shortcuts as hints.
  const commands = useCommandList();
  const actions = useMemo<PaletteSource>(
    () => ({
      id: "actions",
      title: "Actions",
      emptyQuery: true,
      limit: 8,
      items: commands
        .filter((c) => c.id !== OPEN_ID && c.palette !== false)
        .map((c) => ({
          id: c.id,
          title: c.title,
          aliases: c.aliases,
          keys: c.keys ? formatKeys(c.keys, platform) : undefined,
          run: () => void c.run(),
        })),
    }),
    [commands, platform],
  );
  const registered = useSyncExternalStore(store.subscribe, store.list);
  const panel = useMemo(() => {
    if (!panelState) return null;
    for (const source of registered) {
      if (Array.isArray(source.items)) {
        const latest = source.items.find((item) => item.panel?.id === panelState.id)?.panel;
        if (latest) return latest;
      }
    }
    return panelState.fallback;
  }, [panelState, registered]);
  // Entries first, then actions, then the rest in rank order.
  const sources = useMemo(() => {
    const entries = registered.filter((s) => s.id === "entries");
    const rest = registered.filter((s) => s.id !== "entries");
    const here = (s: PaletteSource) => !!(s.focus && opener?.closest?.(s.focus));
    const lead = rest
      .filter(here)
      .map((s) => ({ ...s, priority: true, emptyQuery: true }) satisfies PaletteSource);
    return [...lead, ...entries, actions, ...rest.filter((s) => !here(s))];
  }, [registered, actions, opener]);
  const groups = useResults(isOpen ? query : "", sources);

  const ctx = useMemo<Ctx>(
    () => ({
      store,
      isOpen,
      open: (q = "") => {
        setPanel(null);
        restoreFocusOnClose.current = true;
        setOpener(typeof document === "undefined" ? null : document.activeElement);
        setQuery(q);
        setOpen(true);
      },
      openPanel: (p) => {
        restoreFocusOnClose.current = true;
        setOpener(typeof document === "undefined" ? null : document.activeElement);
        setQuery("");
        setPanel({ id: p.id, fallback: p });
        setOpen(true);
      },
      close: () => setOpen(false),
    }),
    [store, isOpen],
  );

  return (
    <PaletteCtx.Provider value={ctx}>
      {children}
      <Palette
        open={isOpen}
        query={query}
        onQuery={setQuery}
        groups={groups}
        scope={scope}
        onClose={() => setOpen(false)}
        // An item runs once the palette is gone and focus is back, so whatever it opens gets focus.
        onClosed={() => {
          const item = pending.current;
          pending.current = null;
          item?.run();
        }}
        panel={panel}
        restoreFocusOnClose={restoreFocusOnClose.current}
        onPanelBack={() => setPanel(null)}
        onRun={(item) => {
          if (item.keepOpen && item.panel) {
            setPanel({ id: item.panel.id, fallback: item.panel });
            return;
          }
          if (item.runImmediately) {
            pending.current = null;
            restoreFocusOnClose.current = false;
            setOpen(false);
            item.run();
            return;
          }
          pending.current = item;
          setOpen(false);
        }}
      />
    </PaletteCtx.Provider>
  );
}
