import type { Scheme } from "./tokens";

/** What the user picked; "system" follows the OS. */
export type ThemeMode = "light" | "dark" | "system";

/** Where a shell keeps per-device preferences (desktop: localStorage; mobile: AsyncStorage). */
export interface PreferenceStore {
  get(key: string): string | null;
  set(key: string, value: string): void;
}

/** The preference key for the theme mode. */
export const THEME_KEY = "theme";

export function parseMode(v: string | null | undefined): ThemeMode {
  return v === "light" || v === "dark" || v === "system" ? v : "system";
}

export function resolveMode(mode: ThemeMode, osDark: boolean): Scheme {
  return mode === "system" ? (osDark ? "dark" : "light") : mode;
}

/** Reads the saved mode; a store that throws counts as nothing saved. */
export function readMode(store: PreferenceStore | undefined): ThemeMode {
  try {
    return parseMode(store?.get(THEME_KEY));
  } catch {
    return "system";
  }
}
