/**
 * A plain-text excerpt of a note's Markdown: front matter, code fences, headings marks, emphasis,
 * list and quote markers dropped, links and images reduced to their words, whitespace collapsed.
 */
export function excerptOf(body: string, max = 200): string {
  let s = body.replace(/\r\n?/g, "\n");
  s = s.replace(/^---\n[\s\S]*?\n---\n?/, "");
  s = s.replace(/```[\s\S]*?```/g, " ");
  s = s.replace(/!\[([^\]]*)\]\([^)]*\)/g, "$1");
  s = s.replace(/\[([^\]]*)\]\([^)]*\)/g, "$1");
  s = s.replace(/<[^>]+>/g, " ");
  s = s.replace(/^\s{0,3}(#{1,6}|>+|[-*+]|\d+[.)])\s+/gm, "");
  s = s.replace(/(\*\*|__|\*|_|~~|`)/g, "");
  s = s.replace(/\s+/g, " ").trim();
  return s.length > max ? `${s.slice(0, max - 1).trimEnd()}…` : s;
}
