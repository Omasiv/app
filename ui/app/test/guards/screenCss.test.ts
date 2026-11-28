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
  "account-sections.css": [
    ".pr-acct-form input::placeholder",
    '.pr-acct-form input[aria-invalid="true"]',
  ],
  "add-site.css": [".as-capsule button", ".as-search input"],
  "content-list.css": [
    '.pr-card-cell > input[type="checkbox"]',
    '.pr-chips button[aria-pressed="true"]',
    '.pr-draft-row > input[type="checkbox"]',
    ".pr-media-grid button",
  ],
  "controls.css": [
    ".ctl-field input",
    ".ctl-field input::placeholder",
    '.pr-page button[role="switch"]',
    '.pr-settings button[role="switch"]',
  ],
  "crosspost.css": [".pp-field select", ".pp-field:not(.pp-compose) textarea"],
  "dialogs.css": [".pr-body-module .pe-toolbar button"],
  "editor-panels.css": [
    ".pf-validation li button",
    ".pr-fields .pf-has-error input",
    ".pr-fields .pf-has-error select",
    ".pr-fields .pf-has-error textarea",
    ".pr-fields .pf-tags button",
    '.pr-fields input[type="checkbox"]',
    '.pr-fields input[type="radio"]',
  ],
  "entry-editor.css": [".pe-rail button", '.pr-header-group button[aria-pressed="true"]'],
  "entry-list.css": [
    ".pr-fp-set button",
    '.pr-list-module .pr-entries .pr-draft-row > input[type="checkbox"]',
    ".pr-view-icons button",
    '.pr-view-icons button[aria-pressed="true"]',
  ],
  "explore.css": [
    ".ex-chips button",
    '.ex-chips button[aria-checked="true"]',
    ".ex-folder input",
    ".ex-search input",
  ],
  "header.css": [
    ".pr-crumb button",
    ".pr-crumb button:hover",
    ".pr-draft-row > button",
    ".pr-entries .pr-row-actions button",
    ".pr-header-actions button",
  ],
  "home.css": [".hm-filter input", ".hm-filter input:focus-visible", ".hm-sort select"],
  "layout.css": [
    '.pr-entry-bar > section[aria-label="Image references"] > button',
    '.pr-entry-bar > section[aria-label="Image references"] > button:first-child',
    '.pr-entry-bar > section[aria-label="Image references"] > button:hover:not(:disabled)',
    ".pr-entry-bar button",
    ".pr-header button",
    '.pr-list-cards .pr-card-cell > input[type="checkbox"]',
  ],
  "library.css": [
    ".lib-fld input",
    ".lib-hl button",
    ".lib-hseg button",
    '.lib-hseg button[aria-pressed="true"]',
    ".lib-search input",
  ],
  "lists.css": [
    '.pr-entries .pr-draft-row > input[type="checkbox"]',
    ".pr-tabs button",
    '.pr-tabs button[aria-pressed="true"]',
  ],
  "maps-colour.css": [".pr-map-display-row > input"],
  "maps-edit.css": [".pr-map-hidden-row button"],
  "maps-tools.css": [
    ".pr-map-search-results button",
    ".pr-map-search-results button:focus-visible",
    ".pr-map-search-results button:hover",
  ],
  "media.css": [
    '.md-angle input[type="number"]',
    ".md-bindrow select",
    ".md-field textarea",
    ".md-gpre button",
    '.md-gpre button[aria-checked="true"]',
    ".md-picker-bar input",
    ".md-sort select",
    '.md-stopc input[type="color"]',
  ],
  "motion.css": [".pr-settings button", ".pr-settings button:not(:disabled):active"],
  "notes.css": [".pr-note-empty > button", ".pr-notes-tools > button"],
  "open-web.css": [
    ".ow-mseg button",
    '.ow-mseg button[aria-disabled="true"]',
    '.ow-opt input[type="checkbox"]',
    ".ow-seg button",
    ".ow-text textarea",
  ],
  "reader-flat.css": [
    '.mf-fields input:not([type="checkbox"])',
    ".rd-add-btn > button",
    ".rd-next > button",
  ],
  "reader.css": [
    ".rd-mopt select",
    ".rd-quotepill button",
    ".rd-quotepill button + button",
    ".rd-quotepill button:hover:not(:disabled)",
    ".rd-react-as select",
    ".rd-readbar button",
    ".rd-readbar button:disabled",
    ".rd-readbar button:has(> svg:only-child)",
    ".rd-readbar button:hover:not(:disabled)",
    '.rd-readbar button[aria-pressed="true"]',
    ".rd-search input",
  ],
  "settings-flat.css": [".xs-pane input", ".xs-pane select"],
  "settings.css": [
    ".dc-field button",
    ".dc-field input",
    ".pr-row-form input",
    '.pr-settings .pr-radio input[type="radio"]',
    ".pr-settings button",
    '.pr-settings input:not([type="checkbox"]):not([type="radio"])',
    ".pr-settings select",
    ".pr-sync-opt input",
  ],
  "shell.css": [
    ".pr-sidebar button:not(.pr-sidebar-foot)",
    '.pr-sidebar button:not(.pr-sidebar-foot):not([aria-current="page"])',
    '.pr-sidebar li > button:hover:not([aria-current="page"])',
  ],
  "site-tools.css": [
    ".pr-term-pick select",
    ".pr-term-target input",
    '.pr-terms input[type="checkbox"]',
  ],
  "start.css": [".pr-start .rd-first button"],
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
