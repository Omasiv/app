/**
 * Wraps the first occurrence of `needle` inside `root` in <mark> elements, ignoring white space
 * (a selection across paragraphs has newlines the rendered text does not). Returns false when
 * the passage is not in the text any more: the highlight stays in the list, untinted.
 */
export function markText(root: HTMLElement, needle: string): boolean {
  const want = needle.replace(/\s+/g, "");
  if (!want) return false;
  const walker = root.ownerDocument.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  const chars: { node: Text; at: number }[] = [];
  let hay = "";
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    const text = (n as Text).data;
    for (let i = 0; i < text.length; i++) {
      if (/\s/.test(text[i])) continue;
      chars.push({ node: n as Text, at: i });
      hay += text[i];
    }
  }
  const start = hay.indexOf(want);
  if (start < 0) return false;
  const end = start + want.length - 1;
  // Per text node, the span to wrap; later nodes first so earlier offsets stay valid.
  const spans = new Map<Text, [number, number]>();
  for (let i = start; i <= end; i++) {
    const { node, at } = chars[i];
    const cur = spans.get(node);
    spans.set(node, cur ? [cur[0], at + 1] : [at, at + 1]);
  }
  for (const [node, [from, to]] of [...spans].reverse()) {
    const range = root.ownerDocument.createRange();
    range.setStart(node, from);
    range.setEnd(node, to);
    const mark = root.ownerDocument.createElement("mark");
    mark.className = "lib-mark";
    range.surroundContents(mark);
  }
  return true;
}

/**
 * A passage as a Markdown quote that names its source: what "Copy as quote" puts on the clipboard.
 * The source is linked when it has an address, and named only when it does not.
 */
export function asQuote(text: string, title: string, url?: string): string {
  const body = text
    .trim()
    .split(/\n+/)
    .map((l) => `> ${l}`)
    .join("\n>\n");
  const cite = url ? `[${title}](${url})` : title;
  return `${body}\n>\n> — ${cite}\n`;
}

/**
 * The text selected inside box, and where its start sits in the box so a toolbar can float above
 * it. Null when nothing is selected there.
 */
export function selectionIn(box: HTMLElement): { text: string; x: number; y: number } | null {
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0 || sel.isCollapsed) return null;
  const range = sel.getRangeAt(0);
  const text = sel.toString().trim();
  if (!text || !box.contains(range.commonAncestorContainer)) return null;
  const r = range.getBoundingClientRect();
  const b = box.getBoundingClientRect();
  // 40px up: the toolbar sits above the selection.
  return { text, x: Math.max(0, r.left - b.left), y: Math.max(0, r.top - b.top - 40) };
}
