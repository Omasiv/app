// Design tokens from the design canvas's Foundation board. Plain data: no DOM,
// no React, so the mobile app shares it.

export type Scheme = "light" | "dark";

export const colors = {
  light: {
    win: "#ffffff", // one surface: the panel colour
    frost: "#ecebe8", // the frosted pills' tint (the old window colour)
    glass: "#fafaf8db", // 86%
    panel: "#ffffff",
    sunk: "#f2f2ef",
    line: "#e1e0dc",
    hair: "#00000012",
    text: "#1b1b1a",
    muted: "#55554f",
    faint: "#66665f",
    accent: "#3451b2",
    accentWeak: "#e6eafa",
    accentInk: "#ffffff",
    green: "#1b6e40",
    greenBg: "#e2f2e8",
    blue: "#2252b8",
    blueBg: "#e5edfb",
    violet: "#6a3db5",
    violetBg: "#efe8fa",
    amber: "#7a5000",
    amberBg: "#fcefd2",
    red: "#b42318",
    redBg: "#fde8e6",
    dangerInk: "#ffffff", // label on a red fill
    scrim: "#1e1e1c47", // dim behind dialogs, 28%
  },
  dark: {
    win: "#1d1d1c", // one surface: the panel colour
    frost: "#121211", // the frosted pills' tint (the old window colour)
    glass: "#222220db",
    panel: "#1d1d1c",
    sunk: "#262624",
    line: "#33332f",
    hair: "#ffffff12",
    text: "#ececea",
    muted: "#b0b0aa",
    faint: "#9a9a94",
    accent: "#8ea6f2",
    accentWeak: "#263051",
    accentInk: "#0f1320",
    green: "#7bd8a3",
    greenBg: "#16301f",
    blue: "#9dbcff",
    blueBg: "#1a2742",
    violet: "#c9aff7",
    violetBg: "#2a2040",
    amber: "#f2c36b",
    amberBg: "#342912",
    red: "#ffa199",
    redBg: "#3d1c19",
    dangerInk: "#2a0f0c",
    scrim: "#00000080", // 50%
  },
} as const satisfies Record<Scheme, Record<string, string>>;

export type ColorName = keyof (typeof colors)["light"];

/** Entry and sync states; each has a colour and a background, and a Tamagui sub-theme. */
export const states = [
  { name: "published", fg: "green", bg: "greenBg" },
  { name: "draft", fg: "blue", bg: "blueBg" },
  { name: "new", fg: "violet", bg: "violetBg" },
  { name: "warn", fg: "amber", bg: "amberBg" },
  { name: "error", fg: "red", bg: "redBg" },
] as const satisfies readonly { name: string; fg: ColorName; bg: ColorName }[];

export type StateName = (typeof states)[number]["name"];

export const shadows = {
  light: {
    shadow: "none", // the page is flat; only floating layers cast a shadow
    float: "0 2px 6px rgba(0,0,0,.08), 0 16px 40px rgba(0,0,0,.14)",
  },
  dark: {
    shadow: "none",
    float: "0 2px 6px rgba(0,0,0,.4), 0 16px 40px rgba(0,0,0,.5)",
  },
} as const;

/** px. Pills 34 tall (radius 17), panels 14, inputs 8, chips 10. */
export const radius = { input: 8, chip: 10, panel: 14, pill: 17, round: 999 } as const;

/** Window widths (px) at and below which layouts narrow: md drops side columns, sm stacks panes. */
export const breakpoints = { md: 900, sm: 760 } as const;

export const space = { 1: 4, 2: 8, 2.5: 10, 3: 12, 4: 16, 5: 24, 6: 32 } as const;

/** px. meta 11, label 11.5, body 13, toolbar title 15, page 18, display 26. */
export const fontSize = {
  meta: 11,
  label: 11.5,
  body: 13,
  title: 15,
  page: 18,
  display: 26,
} as const;

export const fonts = {
  ui: '-apple-system, BlinkMacSystemFont, "SF Pro Text", Inter, system-ui, sans-serif',
  reading: '"Source Serif 4", Georgia, serif',
  mono: '"JetBrains Mono", ui-monospace, "SF Mono", Menlo, Consolas, monospace',
} as const;

/** Heights in px: toolbar pills, in-panel buttons (and small ones), inputs, nav rows, chips. */
export const size = {
  pill: 34,
  button: 30,
  buttonSmall: 26,
  input: 30,
  row: 30,
  chip: 20,
} as const;
