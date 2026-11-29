/// <reference types="node" />
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { colors, cssVariables, states, config, type ThemeName } from "../src";

// Every stylesheet, as text.
const stylesheets = (): string[] => {
  const dirs = [
    ...readdirSync("ui").map((p) => join("ui", p, "src", "styles")),
    "desktop/frontend/src",
  ];
  return dirs.flatMap((d) => {
    try {
      return readdirSync(d)
        .filter((f) => f.endsWith(".css"))
        .map((f) => readFileSync(join(d, f), "utf8"));
    } catch {
      return [];
    }
  });
};

describe("theme tokens", () => {
  it("light and dark have the same colour keys", () => {
    expect(Object.keys(colors.dark).sort()).toEqual(Object.keys(colors.light).sort());
  });

  it("uses the Foundation board's accent", () => {
    expect(colors.light.accent).toBe("#5b54c8");
    expect(colors.dark.accent).toBe("#a39cff");
  });

  it("gives every state a colour and a background in both schemes", () => {
    for (const scheme of ["light", "dark"] as const) {
      for (const s of states) {
        expect(colors[scheme][s.fg], `${scheme} ${s.name}`).toMatch(/^#/);
        expect(colors[scheme][s.bg], `${scheme} ${s.name} bg`).toMatch(/^#/);
      }
    }
  });

  it("uses the panel colour for the page background", () => {
    for (const s of ["light", "dark"] as const) {
      expect(cssVariables(s)).toContain(`--color-bg: ${colors[s].panel};`);
    }
  });

  it("keeps the frosted pills' tint on the old window colour", () => {
    expect(colors.light.frost).toBe("#f6f1e9");
    expect(colors.dark.frost).toBe("#141219");
    expect(stylesheets().join("\n")).toMatch(/--pblur-tint:[^;]*var\(--frost\)/);
  });

  it("leaves floating layers their shadow", () => {
    expect(cssVariables("dark")).toContain("--float: 0 2px 6px");
  });

  it("draws no cards: the Reader and Explore panes, sidebar, and dock are flat", () => {
    // The body of every top-level rule whose whole selector list is `sel`.
    const rules = (sel: string): string[] =>
      stylesheets().flatMap((s) =>
        [...s.replace(/\/\*[\s\S]*?\*\//g, "").matchAll(/(?<=^|\})\s*([^{}@]+?)\s*\{([^{}]*)\}/g)]
          .filter((m) => m[1].trim() === sel)
          .map((m) => m[2]),
      );
    for (const sel of [
      ".rd-plist",
      ".rd-art",
      ".ex-lists",
      ".ex-open",
      ".pr-sidebar",
      ".pr-sidebar-dock",
    ]) {
      const bodies = rules(sel);
      expect(bodies.length, sel).toBeGreaterThan(0);
      for (const body of bodies) {
        expect(body, sel).not.toMatch(/box-shadow:\s*(?!none)/);
        expect(body, sel).not.toMatch(/border-radius/);
        expect(body, sel).not.toMatch(/background:\s*var\(--(panel|glass)\)/);
      }
    }
    expect(rules(".pr-sidebar").join("\n")).toMatch(/border-right:\s*1px solid var\(--hair\)/);
    expect(rules(".pr-sidebar-dock").join("\n")).toMatch(/border-top:\s*1px solid var\(--hair\)/);
    // An empty dock goes, its line with it, so no stray hairline is left in the sidebar.
    expect(rules(".pr-sidebar-dock:not(:has(> :not([hidden]):not(:empty)))").join("\n")).toMatch(
      /display:\s*none/,
    );
  });

  it("defines every CSS variable the stylesheets use", () => {
    for (const scheme of ["light", "dark"] as const) {
      const css = cssVariables(scheme);
      const sheets = stylesheets();
      const local = new Set(
        sheets.flatMap((s) => [...s.matchAll(/(--[a-z0-9-]+)\s*:/g)].map((m) => m[1])),
      );
      const used = new Set(
        sheets.flatMap((s) => [...s.matchAll(/var\((--[a-z0-9-]+)\s*\)/g)].map((m) => m[1])),
      );
      expect(used.size).toBeGreaterThan(5);
      // --ind-* are set by a component at run time (the travelling tab highlight), not by a theme.
      for (const v of used)
        if (!v.startsWith("--ind-") && !local.has(v))
          expect(css, `${scheme} ${v}`).toContain(`${v}:`);
    }
  });

  it("makes Tamagui themes for each scheme and state", () => {
    const names = Object.keys(config.themes);
    for (const t of [
      "light",
      "dark",
      "light_draft",
      "dark_error",
      "light_published",
      "dark_new",
      "light_warn",
    ])
      expect(names).toContain(t);
  });
});

describe("first paint", () => {
  it("index.html paints the window colour of both schemes before the bundle runs", () => {
    const html = readFileSync("desktop/frontend/index.html", "utf8");
    expect(html).toContain(
      `:root[data-theme="dark"]{background:${colors.dark.panel};color-scheme:dark}`,
    );
    expect(html).toContain(
      `:root[data-theme="light"]{background:${colors.light.panel};color-scheme:light}`,
    );
  });
  it("danger ink is readable on the danger colour in both schemes", () => {
    const lum = (hex: string) => {
      const c = [1, 3, 5]
        .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
        .map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
      return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2];
    };
    const ratio = (a: string, b: string) => {
      const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p);
      return (x + 0.05) / (y + 0.05);
    };
    for (const s of ["light", "dark"] as const)
      expect(ratio(colors[s].red, colors[s].dangerInk), s).toBeGreaterThanOrEqual(4.5);
  });
  it("mind map kind colours are 4.5:1 on the panel in both schemes and differ from each other", () => {
    const lum = (hex: string) => {
      const c = [1, 3, 5]
        .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
        .map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
      return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2];
    };
    const ratio = (a: string, b: string) => {
      const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p);
      return (x + 0.05) / (y + 0.05);
    };
    const kinds = [
      "mapEntry",
      "mapNote",
      "mapSaved",
      "mapLink",
      "mapTag",
      "mapPlan",
      "mapMissing",
    ] as const;
    for (const s of ["light", "dark"] as const) {
      for (const k of kinds)
        expect(ratio(colors[s][k], colors[s].panel), `${s} ${k}`).toBeGreaterThanOrEqual(4.5);
      expect(new Set(kinds.map((k) => colors[s][k])).size).toBe(kinds.length);
    }
  });
  it("theme names are typed", () => {
    const ok: ThemeName[] = ["light", "dark_draft", "light_error"];
    // @ts-expect-error a misspelt state is not a theme
    const bad: ThemeName = "light_publishd";
    expect(ok.every((n) => n in config.themes)).toBe(true);
    expect(bad in config.themes).toBe(false);
  });
});
