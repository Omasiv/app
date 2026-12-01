import { PALETTE_NAMES, type PaletteName, type Scheme } from "./tokens";

/** What the user picked; "system" follows the OS. */
export type ThemeMode = "light" | "dark" | "system";

/** Where a shell keeps per-device preferences (desktop: localStorage; mobile: AsyncStorage). */
export interface PreferenceStore {
  get(key: string): string | null;
  set(key: string, value: string): void;
}

/** The preference key for the theme mode. */
export const THEME_KEY = "theme";

/** The preference key for the colour palette. */
export const PALETTE_KEY = "palette";

export function parseMode(v: string | null | undefined): ThemeMode {
  return v === "light" || v === "dark" || v === "system" ? v : "system";
}

export function parsePalette(v: string | null | undefined): PaletteName {
  return (PALETTE_NAMES as readonly string[]).includes(v ?? "") ? (v as PaletteName) : "default";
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

/** Reads the saved palette; a store that throws counts as nothing saved. */
export function readPalette(store: PreferenceStore | undefined): PaletteName {
  try {
    return parsePalette(store?.get(PALETTE_KEY));
  } catch {
    return "default";
  }
}
