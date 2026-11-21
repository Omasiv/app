import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { tags as t } from "@lezer/highlight";

/**
 * Colours for the Markdown source: headings and links stand out, the marks
 * around them ("##", "**", "[", "](", ">") recede. The colours are the app's
 * theme variables, so light, dark and any future theme follow by themselves.
 */
const style = HighlightStyle.define([
  {
    tag: [t.heading1, t.heading2, t.heading3, t.heading4, t.heading5, t.heading6],
    color: "var(--text)",
    fontWeight: "700",
  },
  { tag: t.strong, fontWeight: "700" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strikethrough, textDecoration: "line-through", color: "var(--muted)" },
  { tag: t.link, color: "var(--accent)" },
  { tag: t.url, color: "var(--accent)", textDecoration: "underline" },
  {
    tag: t.monospace,
    color: "var(--violet, var(--accent))",
    background: "var(--sunk)",
    borderRadius: "4px",
  },
  { tag: t.quote, color: "var(--muted)", fontStyle: "italic" },
  { tag: t.processingInstruction, color: "var(--faint)" },
  { tag: t.contentSeparator, color: "var(--faint)" },
  { tag: t.list, color: "var(--accent)" },
  { tag: t.comment, color: "var(--faint)", fontStyle: "italic" },
  // Code inside fenced blocks.
  {
    tag: [t.keyword, t.operatorKeyword, t.modifier, t.controlKeyword],
    color: "var(--violet, #6a3db5)",
  },
  { tag: [t.string, t.special(t.string), t.regexp], color: "var(--green, #1b6e40)" },
  { tag: [t.number, t.bool, t.null, t.atom], color: "var(--amber, #7a5000)" },
  {
    tag: [
      t.function(t.variableName),
      t.function(t.propertyName),
      t.definition(t.function(t.variableName)),
    ],
    color: "var(--accent)",
  },
  { tag: [t.typeName, t.className, t.namespace], color: "var(--blue, var(--accent))" },
  { tag: [t.propertyName, t.attributeName], color: "var(--text)" },
  { tag: [t.tagName, t.angleBracket], color: "var(--red, #b42318)" },
  { tag: [t.punctuation, t.bracket, t.operator], color: "var(--muted)" },
]);

/** Syntax highlighting for the body editor. */
export const markdownHighlight = syntaxHighlighting(style);
