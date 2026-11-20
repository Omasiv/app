import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { tags as t } from "@lezer/highlight";

/**
 * Colours for the Markdown source: headings and links stand out, the marks
 * around them ("##", "**", "[", "](", ">") recede. The colours are the app's
 * theme variables, so light, dark and any future theme follow by themselves.
 */
const style = HighlightStyle.define([
  { tag: [t.heading1, t.heading2, t.heading3, t.heading4, t.heading5, t.heading6], color: "var(--text)", fontWeight: "700" },
  { tag: t.strong, fontWeight: "700" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strikethrough, textDecoration: "line-through", color: "var(--muted)" },
  { tag: t.link, color: "var(--accent)" },
  { tag: t.url, color: "var(--accent)", textDecoration: "underline" },
  { tag: t.monospace, color: "var(--violet, var(--accent))", background: "var(--sunk)", borderRadius: "4px" },
  { tag: t.quote, color: "var(--muted)", fontStyle: "italic" },
  { tag: t.processingInstruction, color: "var(--faint)" },
  { tag: t.contentSeparator, color: "var(--faint)" },
  { tag: t.list, color: "var(--accent)" },
  { tag: t.comment, color: "var(--faint)" },
]);

/** Syntax highlighting for the body editor. */
export const markdownHighlight = syntaxHighlighting(style);
