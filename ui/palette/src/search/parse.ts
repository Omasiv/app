import type { PaletteSource, Prefix } from "./types";

/** "> new" → prefix ">" and text "new"; a prefix counts only as the first character. */
export function parseQuery(raw: string): { prefix: Prefix; text: string } {
  const first = raw.trimStart()[0];
  if (first === ">" || first === "@" || first === "#")
    return { prefix: first, text: raw.trimStart().slice(1).trim() };
  return { prefix: null, text: raw.trim() };
}

/** Whether a source answers this prefix: ">" only actions, "@" only @ sources. */
export function wanted(source: PaletteSource, prefix: Prefix): boolean {
  if (prefix === ">") return source.id === "actions";
  if (prefix === "@" || prefix === "#") return source.prefix === prefix;
  return true;
}

/** Before typing, only sources that ask to be shown. */
export function visibleWhenEmpty(source: PaletteSource, text: string): boolean {
  return text !== "" || !!source.emptyQuery;
}
