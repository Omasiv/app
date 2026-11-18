/** A saved item the editor can link to or quote. */
export interface Reference {
  id: string;
  title: string;
  url: string;
  /** A discussion page (Hacker News); absent = none. */
  discussion?: string;
  site: string;
  note?: string;
}

/** Where the editor gets saved items from; the app wires it to the core. */
export interface ReferenceSource {
  list(): Promise<Reference[]>;
  /** The saved copy's text ("" = none) and the item's highlights. */
  copy(id: string): Promise<{ text: string; highlights: string[] }>;
}

const escapeTitle = (t: string) => t.replace(/([[\]\\])/g, "\\$1");

/** `[title](url)`, to the discussion when asked and there is one. */
export function formatLink(r: Reference, useDiscussion: boolean): string {
  const url = useDiscussion && r.discussion ? r.discussion : r.url;
  return `[${escapeTitle(r.title || url)}](${url})`;
}

/**
 * The passage as one blockquote with an attribution line. Line starts that
 * would become a heading or a nested quote are escaped.
 */
export function formatQuote(text: string, r: Reference): string {
  const lines = text
    .replace(/\r\n?/g, "\n")
    .split("\n")
    .map((l) => l.trim());
  while (lines.length && lines[0] === "") lines.shift();
  while (lines.length && lines[lines.length - 1] === "") lines.pop();
  // "#" and ">" start a heading or a nested quote; a line of only "-" or "="
  // turns the line above into a heading.
  const escape = (l: string) => (/^[#>]/.test(l) || /^(-+|=+)$/.test(l) ? `\\${l}` : l);
  const body = lines.map((l) => (l === "" ? ">" : `> ${escape(l)}`));
  return [...body, ">", `> — ${formatLink(r, false)}`].join("\n") + "\n";
}
