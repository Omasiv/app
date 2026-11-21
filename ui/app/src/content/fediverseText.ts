const DROP = new Set(["SCRIPT", "STYLE", "TEMPLATE", "IFRAME", "OBJECT", "EMBED", "NOSCRIPT"]);
const BLOCK = new Set([
  "P",
  "DIV",
  "BLOCKQUOTE",
  "LI",
  "UL",
  "OL",
  "PRE",
  "H1",
  "H2",
  "H3",
  "H4",
  "H5",
  "H6",
]);

/**
 * A server's reply markup as plain text: paragraphs and line breaks kept,
 * every tag and attribute dropped, scripts and styles dropped with their
 * content. Replies are shown as text, never as markup, so nothing a remote
 * server sends can run or load in the app.
 */
export function htmlToText(html: string): string {
  if (!html) return "";
  const doc = new DOMParser().parseFromString(html, "text/html"); // inert: nothing in it runs or loads
  let out = "";
  const walk = (n: Node) => {
    if (n.nodeType === Node.TEXT_NODE) {
      out += n.textContent ?? "";
      return;
    }
    if (n.nodeType !== Node.ELEMENT_NODE) return;
    const el = n as Element;
    if (DROP.has(el.tagName)) return;
    if (el.tagName === "BR") {
      out += "\n";
      return;
    }
    el.childNodes.forEach(walk);
    if (BLOCK.has(el.tagName)) out += "\n\n";
  };
  doc.body.childNodes.forEach(walk);
  return out.replace(/\n{3,}/g, "\n\n").trim();
}

/** Characters as a server counts them: one per code point, every link a fixed 23. */
export function countChars(text: string): number {
  return [...text.replace(/https?:\/\/\S+/g, "x".repeat(23))].length;
}

/** Only http(s) addresses are opened or linked. */
export const isWebUrl = (u: string) => /^https?:\/\//i.test(u);
