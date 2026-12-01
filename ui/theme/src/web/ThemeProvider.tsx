import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { TamaguiProvider } from "@tamagui/core";
import { config, themeFor } from "../config";
import { cssVariables } from "../css";
import {
  PALETTE_KEY,
  readMode,
  readPalette,
  resolveMode,
  THEME_KEY,
  type PreferenceStore,
  type ThemeMode,
} from "../mode";
import { PALETTE_NAMES, type PaletteName, type Scheme } from "../tokens";

const DARK = "(prefers-color-scheme: dark)";

/**
 * Every palette's CSS variables, keyed by data-palette and data-theme on <html>; written once. The
 * default palette needs no data-palette, so its rules are the plain ones.
 */
function ensureStyle() {
  if (typeof document === "undefined" || document.head.querySelector("style[data-pr-theme]"))
    return;
  const el = document.createElement("style");
  el.dataset.prTheme = "";
  el.textContent = PALETTE_NAMES.map((p) => {
    const sel = (s: Scheme) =>
      p === "default"
        ? s === "light"
          ? ':root, :root[data-theme="light"]'
          : ':root[data-theme="dark"]'
        : `:root[data-palette="${p}"][data-theme="${s}"]`;
    return (
      `${sel("light")} {\n${cssVariables("light", p)}\ncolor-scheme: light;\n}\n` +
      `${sel("dark")} {\n${cssVariables("dark", p)}\ncolor-scheme: dark;\n}\n`
    );
  }).join("");
  document.head.appendChild(el);
}

// As soon as the module loads, before React renders anything.
ensureStyle();

const osDark = () => typeof window !== "undefined" && !!window.matchMedia?.(DARK).matches;

export interface ThemeModeValue {
  mode: ThemeMode;
  resolved: Scheme;
  palette: PaletteName;
  setMode(mode: ThemeMode): void;
  setPalette(palette: PaletteName): void;
}

const Ctx = createContext<ThemeModeValue | null>(null);

/** The current theme mode; only inside ThemeProvider. */
export function useThemeMode(): ThemeModeValue {
  const v = useContext(Ctx);
  if (!v) throw new Error("useThemeMode needs a ThemeProvider");
  return v;
}

export interface ThemeProviderProps {
  /** Per-device preferences; without one the mode lasts until reload. */
  store?: PreferenceStore;
  children: ReactNode;
}

/** Tamagui plus light / dark / system, saved per device, mirrored on <html data-theme>. */
export function ThemeProvider({ store, children }: ThemeProviderProps) {
  const [mode, setModeState] = useState<ThemeMode>(() => readMode(store));
  const [palette, setPaletteState] = useState<PaletteName>(() => readPalette(store));
  const [dark, setDark] = useState(osDark);

  useEffect(() => {
    const mq = window.matchMedia?.(DARK);
    if (!mq) return;
    const on = (e: { matches: boolean }) => setDark(e.matches);
    mq.addEventListener("change", on);
    return () => mq.removeEventListener("change", on);
  }, []);

  const resolved = resolveMode(mode, dark);

  useLayoutEffect(() => {
    ensureStyle();
    document.documentElement.dataset.theme = resolved;
    document.documentElement.dataset.palette = palette;
  }, [resolved, palette]);
  useLayoutEffect(
    () => () => {
      delete document.documentElement.dataset.theme;
      delete document.documentElement.dataset.palette;
    },
    [],
  );

  const setMode = useCallback(
    (m: ThemeMode) => {
      setModeState(m);
      try {
        store?.set(THEME_KEY, m);
      } catch {
        // A blocked store keeps the choice for this session only.
      }
    },
    [store],
  );

  const setPalette = useCallback(
    (p: PaletteName) => {
      setPaletteState(p);
      try {
        store?.set(PALETTE_KEY, p);
      } catch {
        // A blocked store keeps the choice for this session only.
      }
    },
    [store],
  );

  const value = useMemo(
    () => ({ mode, resolved, palette, setMode, setPalette }),
    [mode, resolved, palette, setMode, setPalette],
  );
  return (
    <Ctx.Provider value={value}>
      <TamaguiProvider config={config} defaultTheme={themeFor(palette, resolved)}>
        {children}
      </TamaguiProvider>
    </Ctx.Provider>
  );
}
