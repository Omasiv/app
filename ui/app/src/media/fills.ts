import type { ImageGradient } from "@pressroom/bridge";

/** What goes behind the picture: nothing (transparent), one colour, or a gradient. */
export type Fill =
  | { mode: "none" }
  | { mode: "solid"; color: string }
  | { mode: "linear"; angle: number; stops: Stop[] }
  | { mode: "radial"; center: "middle" | "top" | "corner"; stops: Stop[] }
  | { mode: "mesh"; colors: [string, string, string, string] };

export interface Stop {
  color: string;
  pos: number;
}
export type FillMode = Fill["mode"];
export const FILL_MODES: FillMode[] = ["none", "solid", "linear", "radial", "mesh"];
export const MODE_LABEL: Record<FillMode, string> = {
  none: "None",
  solid: "Solid",
  linear: "Linear",
  radial: "Radial",
  mesh: "Mesh",
};
export const MESH_WHERE = ["top left", "top right", "bottom left", "bottom right"] as const;

const s = (c: string, p: number): Stop => ({ color: c, pos: p });

export interface Preset {
  name: string;
  fill: Fill;
}
export const PRESETS: Record<Exclude<FillMode, "none">, Preset[]> = {
  solid: [
    ["White", "#ffffff"],
    ["Paper", "#f5f1e8"],
    ["Mist", "#e6e9ef"],
    ["Ink", "#1d2433"],
    ["Black", "#000000"],
    ["Indigo", "#4f5bd5"],
  ].map(([name, color]) => ({ name: name!, fill: { mode: "solid", color: color! } as Fill })),
  linear: [
    ["Dusk", 160, [s("#f7c59f", 0), s("#5b6c8f", 60), s("#24324f", 100)]],
    ["Sea", 135, [s("#9fe2d6", 0), s("#2f6f8e", 100)]],
    ["Ember", 200, [s("#f2c36b", 0), s("#a1562a", 55), s("#3a2f6b", 100)]],
    ["Mint", 90, [s("#d6f5e3", 0), s("#6fc2a0", 100)]],
    ["Slate", 180, [s("#8b93a7", 0), s("#2b3140", 100)]],
    ["Blush", 45, [s("#ffd6e0", 0), s("#c7b8ff", 100)]],
  ].map(([name, angle, stops]) => ({
    name: name as string,
    fill: { mode: "linear", angle: angle as number, stops: stops as Stop[] } as Fill,
  })),
  radial: [
    ["Glow", [s("#ffffff", 0), s("#cfd6ff", 100)]],
    ["Spotlight", [s("#3b4466", 0), s("#0e1220", 100)]],
    ["Sunrise", [s("#ffe2a8", 0), s("#f08a5d", 60), s("#7a3e65", 100)]],
    ["Vignette", [s("#f5f1e8", 40), s("#b8ad96", 100)]],
    ["Lagoon", [s("#b8f0e6", 0), s("#1f6f78", 100)]],
  ].map(([name, stops]) => ({
    name: name as string,
    fill: { mode: "radial", center: "middle", stops: stops as Stop[] } as Fill,
  })),
  mesh: [
    ["Aurora", ["#7ef2c8", "#5b6cf0", "#c38bff", "#1d2a6b"]],
    ["Peach", ["#ffd3b6", "#ffaaa5", "#ffe7a3", "#f48fb1"]],
    ["Lagoon", ["#a8edea", "#4fb3bf", "#fed6e3", "#2c5d8a"]],
    ["Nebula", ["#3a1c71", "#d76d77", "#ffaf7b", "#12123a"]],
    ["Sage", ["#e3eadb", "#9bb59a", "#f4efe1", "#5d7a64"]],
  ].map(([name, colors]) => ({
    name: name as string,
    fill: { mode: "mesh", colors: colors as [string, string, string, string] } as Fill,
  })),
};

/** The fill a mode starts with when it is chosen. */
export const firstOf = (mode: FillMode): Fill =>
  mode === "none" ? { mode: "none" } : PRESETS[mode][0]!.fill;

/** CSS for showing a fill on screen: the same picture the core paints. */
export function fillCss(f: Fill): string {
  const stops = (st: Stop[]) =>
    [...st]
      .sort((a, b) => a.pos - b.pos)
      .map((x) => `${x.color} ${x.pos}%`)
      .join(",");
  switch (f.mode) {
    case "none":
      return "transparent";
    case "solid":
      return f.color;
    case "linear":
      return `linear-gradient(${f.angle}deg,${stops(f.stops)})`;
    case "radial":
      return `radial-gradient(circle at ${f.center === "middle" ? "50% 50%" : f.center === "top" ? "50% 0" : "0 0"},${stops(f.stops)})`;
    case "mesh": {
      const c = f.colors;
      return `radial-gradient(at 0% 0%,${c[0]} 0,transparent 60%),radial-gradient(at 100% 0%,${c[1]} 0,transparent 60%),radial-gradient(at 0% 100%,${c[2]} 0,transparent 60%),radial-gradient(at 100% 100%,${c[3]} 0,transparent 60%),${c[3]}`;
    }
  }
}

/** The edit fields for a fill. */
export function fillOps(f: Fill): { background?: string; gradient?: ImageGradient } {
  switch (f.mode) {
    case "none":
      return {};
    case "solid":
      return { background: f.color };
    case "linear":
      return {
        gradient: { kind: "linear", angle: f.angle, stops: f.stops.map((x) => ({ ...x })) },
      };
    case "radial":
      return {
        gradient: { kind: "radial", center: f.center, stops: f.stops.map((x) => ({ ...x })) },
      };
    case "mesh":
      return {
        gradient: { kind: "mesh", colors: [...f.colors] as [string, string, string, string] },
      };
  }
}

export const sameFill = (a: Fill, b: Fill) => JSON.stringify(a) === JSON.stringify(b);

export interface CanvasPreset {
  name: string;
  hint: string;
  size: { w: number; h: number } | null;
}
export const CANVASES: CanvasPreset[] = [
  { name: "Original", hint: "no canvas", size: null },
  { name: "Square", hint: "1:1", size: { w: 1200, h: 1200 } },
  { name: "Link card", hint: "1200 × 630", size: { w: 1200, h: 630 } },
  { name: "Wide", hint: "16:9", size: { w: 1920, h: 1080 } },
  { name: "Portrait", hint: "4:5", size: { w: 1080, h: 1350 } },
  { name: "Story", hint: "9:16", size: { w: 1080, h: 1920 } },
  { name: "Banner", hint: "3:1", size: { w: 1500, h: 500 } },
];
