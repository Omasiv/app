import { createAnimations } from "@tamagui/animations-css/extras";
import { createFont, createTamagui, createTokens } from "@tamagui/core";
import {
  colors,
  fontSize,
  fonts,
  paletteColors,
  PALETTE_NAMES,
  radius,
  size,
  space,
  states,
  type ColorName,
  type PaletteName,
  type Scheme,
  type StateName,
} from "./tokens";

const tokens = createTokens({
  color: Object.fromEntries(
    (["light", "dark"] as const).flatMap((s) =>
      Object.entries(colors[s]).map(([k, v]) => [`${s}_${k}`, v]),
    ),
  ),
  space,
  size,
  radius,
  zIndex: { 0: 0, 1: 100, 2: 200, 3: 300, 4: 400, 5: 500 },
});

const font = (family: string) =>
  createFont({
    family,
    size: fontSize,
    lineHeight: { meta: 16, label: 16, body: 19, title: 20, page: 24, display: 32 },
    weight: { meta: "400", label: "600", body: "400", title: "650", page: "650", display: "650" },
  });

/** A Tamagui theme: the scheme's colours plus the standard keys components read. */
function base(c: Record<ColorName, string>, s: Scheme) {
  return {
    ...c,
    background: c.panel,
    backgroundHover: c.sunk,
    backgroundPress: c.line,
    backgroundFocus: c.sunk,
    color: c.text,
    colorHover: c.text,
    colorPress: c.text,
    colorFocus: c.text,
    borderColor: c.line,
    borderColorHover: c.line,
    borderColorFocus: c.accent,
    borderColorPress: c.line,
    placeholderColor: c.faint,
    outlineColor: c.accent,
    shadowColor: s === "light" ? "rgba(0,0,0,0.08)" : "rgba(0,0,0,0.4)",
  };
}

/** A state sub-theme: colour and background become the state's. */
function state(c: Record<ColorName, string>, s: Scheme, fg: ColorName, bg: ColorName) {
  return { ...base(c, s), color: c[fg], background: c[bg], borderColor: c[fg] };
}

/** A palette's scheme: `light`, `dark` for the default, `paper_dark` and so on for the others. */
type SchemeTheme = Scheme | `${Exclude<PaletteName, "default">}_${Scheme}`;

/** A scheme theme, or one with a state sub-theme (`dark_draft`, `paper_dark_draft`). */
export type ThemeName = SchemeTheme | `${SchemeTheme}_${StateName}`;

/** The Tamagui theme for a palette and scheme: the names the default palette always had. */
export function themeFor(palette: PaletteName, scheme: Scheme): SchemeTheme {
  return palette === "default" ? scheme : `${palette}_${scheme}`;
}

// Every palette's scheme themes and their state sub-themes, under themeFor's names.
const themes: Partial<Record<ThemeName, ReturnType<typeof base>>> = {};
for (const palette of PALETTE_NAMES)
  for (const s of ["light", "dark"] as const) {
    const c = paletteColors(palette, s);
    const name = themeFor(palette, s);
    themes[name] = base(c, s);
    for (const st of states) themes[`${name}_${st.name}`] = state(c, s, st.fg, st.bg);
  }

// Short, CSS-driven transitions (web). Mobile will swap in a native driver.
const animations = createAnimations({
  quick: "ease-out 120ms",
  medium: "ease-in-out 200ms",
});

export const config = createTamagui({
  animations,
  tokens,
  themes: themes as Record<ThemeName, ReturnType<typeof base>>,
  fonts: {
    body: font(fonts.ui),
    heading: font(fonts.ui),
    reading: font(fonts.reading),
    mono: font(fonts.mono),
  },
  defaultFont: "body",
  shorthands: {},
  settings: { allowedStyleValues: "somewhat-strict-web" },
});

export type AppConfig = typeof config;

declare module "@tamagui/web" {
  interface TamaguiCustomConfig extends AppConfig {}
}
