/*
 * Markdown editing on plain text: given a value and its selection, return the new value and
 * selection. No DOM, no React: MarkdownTextArea applies the result to the element.
 */

/** A textarea's text and selection after an edit. Offsets are UTF-16 indices, as in the DOM. */
export interface FormatResult {
  value: string;
  selectionStart: number;
  selectionEnd: number;
}

/** The toolbar's actions, which are also the keyboard shortcuts (see shortcutAction). */
export type FormatAction = "bold" | "italic" | "code" | "link" | "heading" | "list" | "quote";

/** Wraps the selection in a marker, or unwraps it when it is already wrapped. */
export function wrapSelection(
  value: string,
  start: number,
  end: number,
  marker: string,
): FormatResult {
  const m = marker.length;
  const s = Math.min(start, end);
  const e = Math.max(start, end);
  const selected = value.slice(s, e);
  // The selection includes its markers: **x** selected whole.
  if (selected.length >= 2 * m && selected.startsWith(marker) && selected.endsWith(marker)) {
    const inner = selected.slice(m, selected.length - m);
    return {
      value: value.slice(0, s) + inner + value.slice(e),
      selectionStart: s,
      selectionEnd: s + inner.length,
    };
  }
  // The selection sits between its markers: *x* with x selected, or the caret inside **|**.
  // A single * next to another * is a bold marker, not an italic one, so it does not count.
  const before = value.slice(0, s);
  const after = value.slice(e);
  const boldNeighbour = m === 1 && (before.endsWith("**") || after.startsWith("**"));
  if (before.endsWith(marker) && after.startsWith(marker) && !boldNeighbour) {
    return {
      value: before.slice(0, -m) + selected + after.slice(m),
      selectionStart: s - m,
      selectionEnd: e - m,
    };
  }
  // Otherwise wrap. With no selection this inserts the pair with the caret between.
  return {
    value: before + marker + selected + marker + after,
    selectionStart: s + m,
    selectionEnd: e + m,
  };
}

/**
 * Adds a line prefix (`- `, `> `, `## `) to every line the selection touches, or removes it when
 * all of them already have it. Blank lines in a multi-line selection are left alone, so a list
 * does not gain an empty item.
 */
export function togglePrefix(
  value: string,
  start: number,
  end: number,
  prefix: string,
): FormatResult {
  const s = Math.min(start, end);
  let e = Math.max(start, end);
  // A selection that ends at the start of a line does not touch that line.
  if (e > s && value[e - 1] === "\n") e -= 1;
  const lineStart = s === 0 ? 0 : value.lastIndexOf("\n", s - 1) + 1;
  const nl = value.indexOf("\n", e);
  const lineEnd = nl === -1 ? value.length : nl;
  const lines = value.slice(lineStart, lineEnd).split("\n");
  const removing = lines.every((line) => line.startsWith(prefix));

  let firstDelta = 0;
  let totalDelta = 0;
  const out = lines.map((line, i) => {
    let next = line;
    const skip = lines.length > 1 && line.trim() === "";
    if (removing) next = line.slice(prefix.length);
    else if (!skip) next = prefix + line;
    const delta = next.length - line.length;
    if (i === 0) firstDelta = delta;
    totalDelta += delta;
    return next;
  });

  const selectionStart = Math.max(lineStart, s + firstDelta);
  return {
    value: value.slice(0, lineStart) + out.join("\n") + value.slice(lineEnd),
    selectionStart,
    selectionEnd: Math.max(selectionStart, e + totalDelta),
  };
}

/** Inserts [text](url) and selects the url, so typing replaces it. The text is the selection, or "text". */
export function insertLink(value: string, start: number, end: number, url = "url"): FormatResult {
  const s = Math.min(start, end);
  const e = Math.max(start, end);
  const text = value.slice(s, e) || "text";
  const urlStart = s + text.length + 3; // "[" + text + "](" is text.length + 3 characters.
  return {
    value: value.slice(0, s) + `[${text}](${url})` + value.slice(e),
    selectionStart: urlStart,
    selectionEnd: urlStart + url.length,
  };
}

/**
 * Enter on a bulleted line (`- item`, indented or not): a new item with the same indent. Enter on
 * an empty item ends the list: the marker goes and the caret stays on a blank line. Returns null
 * for anything else, so the browser's Enter applies.
 */
export function continueList(value: string, start: number, end: number): FormatResult | null {
  if (start !== end) return null;
  const lineStart = start === 0 ? 0 : value.lastIndexOf("\n", start - 1) + 1;
  const match = /^(\s*)- (.*)$/.exec(value.slice(lineStart, start));
  if (!match) return null;
  const [, indent, body] = match;
  if (body.trim() === "") {
    return {
      value: value.slice(0, lineStart) + value.slice(start),
      selectionStart: lineStart,
      selectionEnd: lineStart,
    };
  }
  const insert = `\n${indent}- `;
  const caret = start + insert.length;
  return {
    value: value.slice(0, start) + insert + value.slice(start),
    selectionStart: caret,
    selectionEnd: caret,
  };
}

/** Applies one toolbar action to the value and selection. */
export function applyAction(
  action: FormatAction,
  value: string,
  start: number,
  end: number,
): FormatResult {
  switch (action) {
    case "bold":
      return wrapSelection(value, start, end, "**");
    case "italic":
      return wrapSelection(value, start, end, "*");
    case "code":
      return wrapSelection(value, start, end, "`");
    case "link":
      return insertLink(value, start, end);
    case "heading":
      return togglePrefix(value, start, end, "## ");
    case "list":
      return togglePrefix(value, start, end, "- ");
    case "quote":
      return togglePrefix(value, start, end, "> ");
  }
}

/** The action for a Cmd/Ctrl key, or null. The caller checks the modifier. */
export function shortcutAction(key: string): FormatAction | null {
  switch (key.toLowerCase()) {
    case "b":
      return "bold";
    case "i":
      return "italic";
    case "k":
      return "link";
    default:
      return null;
  }
}
