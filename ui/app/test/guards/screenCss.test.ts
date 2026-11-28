import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { describe, expect, it } from "vitest";

/*
 * Screen CSS guard: a screen's stylesheet must not restyle a library piece from outside
 * (AGENTS.md section 3). A selector that reaches a raw <button>, <input>, <select> or
 * <textarea> through a descendant or child combinator (`.x button`, `.x > input`), or that names
 * a library class (`.pr-btn`), is how a screen ends up restyling a Button or a field from outside.
 *
 * ALLOWED lists the (file, selector) pairs that still do this today: each one targets a raw
 * element the screen still renders. The test fails when:
 *   - a file has a selector like that which is not in ALLOWED (style the library piece, or
 *     scope the rule to a class on the raw element and add it here);
 *   - an entry in ALLOWED no longer matches anything (delete it: the list only shrinks).
 */

/** The repository root: the nearest folder above the working directory with the pnpm workspace. */
function findRoot(from: string): string {
  for (let dir = from; ; dir = dirname(dir)) {
    if (existsSync(join(dir, "pnpm-workspace.yaml"))) return dir;
    if (dirname(dir) === dir)
      throw new Error("No pnpm-workspace.yaml above the working directory.");
  }
}

const ROOT = findRoot(process.cwd());
const STYLES = "ui/app/src/styles";

const RAW = ["button", "input", "select", "textarea"];
/** A library class name (none exist today; add one here if the library ever ships classes). */
const LIBRARY_CLASS = /\.pr-btn(?![\w-])/;

/**
 * True when the selector's subject (its last element, after the last combinator) is a raw form
 * element reached from an ancestor: `.x button`, `.x > input[type="checkbox"]`, `.x select:hover`.
 * A bare `button` (no ancestor) is the base style, not a descendant rule, so it is not flagged.
 */
function endsInRawElement(selector: string): boolean {
  const flat = selector.replace(/\[[^\]]*\]/g, "[]").replace(/\([^()]*\)/g, "()");
  const parts = flat.split(/\s*[\s>+~]\s*/).filter(Boolean);
  if (parts.length < 2) return false;
  const subject = parts[parts.length - 1]!.replace(/::?[\w-]+(\(\))?/g, "").replace(/\[\]/g, "");
  return RAW.includes(subject);
}

/** Splits a selector list on top-level commas (commas inside `:is(...)` etc. stay put). */
function splitSelectors(list: string): string[] {
  const out: string[] = [];
  let depth = 0;
  let start = 0;
  for (let i = 0; i < list.length; i++) {
    const c = list[i];
    if (c === "(") depth++;
    else if (c === ")") depth--;
    else if (c === "," && depth === 0) {
      out.push(list.slice(start, i));
      start = i + 1;
    }
  }
  out.push(list.slice(start));
  return out.map((s) => s.replace(/\s+/g, " ").trim()).filter(Boolean);
}

/** Every style-rule selector in a stylesheet (at-rule preludes and keyframe steps skipped). */
function selectorsIn(css: string): string[] {
  const text = css.replace(/\/\*[\s\S]*?\*\//g, "");
  const out: string[] = [];
  for (const m of text.matchAll(/([^{}]+)\{/g)) {
    const prelude = m[1]!.trim();
    if (!prelude || prelude.startsWith("@")) continue;
    if (/^((from|to|[\d.]+%)\s*,?\s*)+$/.test(prelude)) continue;
    out.push(...splitSelectors(prelude));
  }
  return out;
}

function screenStylesheets(): string[] {
  return readdirSync(join(ROOT, STYLES))
    .filter((f) => f.endsWith(".css"))
    .sort()
    .map((f) => `${STYLES}/${f}`);
}

/** Every "file: selector" pair that reaches a raw element or a library class. */
function offenders(): string[] {
  const found: string[] = [];
  for (const file of screenStylesheets()) {
    const css = readFileSync(join(ROOT, file), "utf8");
    for (const sel of new Set(selectorsIn(css))) {
      if (endsInRawElement(sel) || LIBRARY_CLASS.test(sel)) found.push(`${file}: ${sel}`);
    }
  }
  return found.sort();
}

/** The selectors that exist today, by stylesheet (see the header). Lists only shrink. */
const ALLOWED_BY_FILE: Record<string, string[]> = {
  "controls.css": [".ctl-field input", ".ctl-field input::placeholder"],
};

const ALLOWED: string[] = Object.entries(ALLOWED_BY_FILE).flatMap(([file, sels]) =>
  sels.map((sel) => `${STYLES}/${file}: ${sel}`),
);

describe("screen stylesheets do not restyle library pieces", () => {
  it("no selector reaches a raw form element or a library class unless allowed", () => {
    const found = offenders();
    const allowed = new Set(ALLOWED);
    const unlisted = found.filter((p) => !allowed.has(p));
    expect(unlisted, "style the library piece, or scope the rule to a raw element").toEqual([]);
  });

  it("every allowed pair still matches (stale entries removed)", () => {
    const found = new Set(offenders());
    const stale = ALLOWED.filter((p) => !found.has(p));
    expect(stale, "delete these entries from ALLOWED").toEqual([]);
  });

  it("the allowlist has no duplicates", () => {
    expect(new Set(ALLOWED).size).toBe(ALLOWED.length);
  });
});
