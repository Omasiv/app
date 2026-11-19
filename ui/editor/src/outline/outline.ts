export interface OutlineItem {
  level: number; // 1 to 6
  text: string;
  /** 1-based line, counted from firstLine. */
  line: number;
}

const fenceOpen = /^ {0,3}(`{3,}|~{3,})/;
const atx = /^ {0,3}(#{1,6})[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$/;
const setext = /^ {0,3}(=+|-+)[ \t]*$/;
const customId = /[ \t]*\{#[^}\s]+\}[ \t]*$/;

/** Headings as they read: without emphasis marks, code ticks or link targets. */
function plain(s: string): string {
  return s
    .replace(customId, "")
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/`+([^`]*)`+/g, "$1")
    .replace(/(\*\*|__|\*|_|~~)/g, "")
    .trim();
}

/**
 * The headings of Markdown text, in order. Headings in code fences and HTML
 * comments do not count. firstLine is the number of the first line of body
 * (1 unless the body follows frontmatter and the caller counts file lines).
 */
export function outline(body: string, firstLine = 1): OutlineItem[] {
  const lines = body.split("\n");
  const out: OutlineItem[] = [];
  let fence = "";
  let comment = false;
  let paragraph = -1; // index of the line that could be a setext heading's text
  for (let i = 0; i < lines.length; i++) {
    const l = lines[i].replace(/\r$/, "");
    if (comment) {
      if (l.includes("-->")) comment = false;
      paragraph = -1;
      continue;
    }
    if (fence) {
      if (new RegExp(`^ {0,3}${fence[0]}{${fence.length},}[ \\t]*$`).test(l)) fence = "";
      continue;
    }
    const open = fenceOpen.exec(l);
    if (open) {
      fence = open[1];
      paragraph = -1;
      continue;
    }
    if (l.trimStart().startsWith("<!--") && !l.includes("-->")) {
      comment = true;
      paragraph = -1;
      continue;
    }
    const h = atx.exec(l);
    if (h) {
      const text = plain(h[2]);
      if (text) out.push({ level: h[1].length, text, line: firstLine + i });
      paragraph = -1;
      continue;
    }
    const u = setext.exec(l);
    if (u && paragraph >= 0) {
      const text = plain(lines[paragraph]);
      if (text) out.push({ level: u[1][0] === "=" ? 1 : 2, text, line: firstLine + paragraph });
      paragraph = -1;
      continue;
    }
    paragraph = l.trim() === "" || /^( {4}|\t)/.test(l) ? -1 : i;
  }
  return out;
}
