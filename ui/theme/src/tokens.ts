// Design tokens from the design canvas's Foundation board. Plain data: no DOM,
// no React, so the mobile app shares it.

export type Scheme = "light" | "dark";

export const colors = {
  light: {
    frost: "#f6f1e9", // the frosted pills' tint (the old window colour)
    glass: "#faf7f0db", // 86%
    panel: "#faf7f0",
    sunk: "#efe9dd",
    line: "#ddd5c5",
    hair: "#00000012",
    text: "#1e1b26",
    muted: "#58546a",
    faint: "#69657a",
    accent: "#5b54c8",
    accentWeak: "#e9e7f8",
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
    // Mind map node kinds: a colour-blind-safe set (blue, green, magenta, grey, olive, violet,
    // orange) that differ in lightness too, each 4.5:1 or better on the panel. Shape tells the
    // kinds apart as well, so colour never works alone.
    mapEntry: "#0b62b5",
    mapNote: "#00785a",
    mapSaved: "#a8316f",
    mapLink: "#4a4f57",
    mapTag: "#7a6a00",
    mapPlan: "#6a3db5",
    mapMissing: "#b45309",
  },
  dark: {
    frost: "#141219", // the frosted pills' tint (the old window colour)
    glass: "#1e1b26db",
    panel: "#1e1b26",
    sunk: "#272431",
    line: "#383445",
    hair: "#ffffff12",
    text: "#efeae0",
    muted: "#b5b0c0",
    faint: "#9d98ab",
    accent: "#a39cff",
    accentWeak: "#2d2954",
    accentInk: "#17142b",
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
    mapEntry: "#7db4f0",
    mapNote: "#4fd1a5",
    mapSaved: "#e58bbd",
    mapLink: "#b8bdc6",
    mapTag: "#e0cd55",
    mapPlan: "#c9aff7",
    mapMissing: "#f0a35a",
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
    float: "0 2px 6px rgba(0,0,0,.08), 0 16px 40px rgba(0,0,0,.14)",
  },
  dark: {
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
  ui: '"Inter Variable", Inter, -apple-system, BlinkMacSystemFont, "SF Pro Text", system-ui, sans-serif',
  reading: '"Newsreader Variable", Newsreader, "Source Serif 4", Georgia, serif',
  mono: '"JetBrains Mono", ui-monospace, "SF Mono", Menlo, Consolas, monospace',
} as const;

/** Heights in px: toolbar pills, in-panel buttons (and small ones), inputs, nav rows, chips. */
export const size = {
  pill: 34,
  button: 30,
  buttonSmall: 26,
  // A dense row of controls (settings rows): the height of a 28 px IconButton beside it.
  buttonRow: 28,
  input: 30,
  row: 30,
  chip: 20,
} as const;
