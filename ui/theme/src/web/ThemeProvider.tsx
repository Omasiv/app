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
import { config } from "../config";
import { cssVariables } from "../css";
import { readMode, resolveMode, THEME_KEY, type PreferenceStore, type ThemeMode } from "../mode";
import type { Scheme } from "../tokens";

const DARK = "(prefers-color-scheme: dark)";

/** Both schemes' CSS variables, keyed by data-theme on <html>; written once. */
function ensureStyle() {
  if (typeof document === "undefined" || document.head.querySelector("style[data-pr-theme]"))
    return;
  const el = document.createElement("style");
  el.dataset.prTheme = "";
  el.textContent =
    `:root, :root[data-theme="light"] {\n${cssVariables("light")}\ncolor-scheme: light;\n}\n` +
    `:root[data-theme="dark"] {\n${cssVariables("dark")}\ncolor-scheme: dark;\n}\n` +
    // Spinner (ui/components). Slower, not stopped, under reduced motion: it still has to read as busy.
    `@keyframes pr-spin { to { transform: rotate(360deg); } }\n` +
    `.pr-spin { animation: pr-spin 0.8s linear infinite; }\n` +
    `@media (prefers-reduced-motion: reduce) { .pr-spin { animation-duration: 2.4s; } }\n`;
  document.head.appendChild(el);
}

// As soon as the module loads, before React renders anything.
ensureStyle();

const osDark = () => typeof window !== "undefined" && !!window.matchMedia?.(DARK).matches;

export interface ThemeModeValue {
  mode: ThemeMode;
  resolved: Scheme;
  setMode(mode: ThemeMode): void;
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
  }, [resolved]);
  useLayoutEffect(() => () => void delete document.documentElement.dataset.theme, []);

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

  const value = useMemo(() => ({ mode, resolved, setMode }), [mode, resolved, setMode]);
  return (
    <Ctx.Provider value={value}>
      <TamaguiProvider config={config} defaultTheme={resolved}>
        {children}
      </TamaguiProvider>
    </Ctx.Provider>
  );
}
