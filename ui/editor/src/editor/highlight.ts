import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { RangeSetBuilder, type Extension } from "@codemirror/state";
import {
  Decoration,
  ViewPlugin,
  type DecorationSet,
  type EditorView,
  type ViewUpdate,
} from "@codemirror/view";
import { tags as t } from "@lezer/highlight";

/**
 * Colours for the Markdown source: headings and links stand out, the marks
 * around them ("##", "**", "[", "](", ">") recede. The colours are the app's
 * theme variables, so light, dark and any future theme follow by themselves.
 */
const style = HighlightStyle.define([
  // Headings step down in size, so a page reads like a page while it is still source.
  { tag: t.heading1, color: "var(--text)", fontWeight: "700", fontSize: "1.4em" },
  { tag: t.heading2, color: "var(--text)", fontWeight: "700", fontSize: "1.22em" },
  { tag: t.heading3, color: "var(--text)", fontWeight: "700", fontSize: "1.08em" },
  { tag: [t.heading4, t.heading5, t.heading6], color: "var(--text)", fontWeight: "700" },
  { tag: t.strong, fontWeight: "700", color: "var(--text)" },
  { tag: t.emphasis, fontStyle: "italic", color: "var(--text)" },
  { tag: t.strikethrough, textDecoration: "line-through", color: "var(--muted)" },
  // A link: its words in the accent colour, its address and brackets receding.
  { tag: t.link, color: "var(--accent)", textDecoration: "underline dotted" },
  { tag: t.url, color: "var(--faint)" },
  {
    tag: t.monospace,
    fontFamily: "var(--font-mono)",
    fontSize: "0.9em",
    color: "var(--violet, var(--accent))",
    background: "var(--sunk)",
    borderRadius: "4px",
  },
  { tag: t.quote, color: "var(--muted)", fontStyle: "italic" },
  { tag: t.processingInstruction, color: "var(--faint)" },
  { tag: t.contentSeparator, color: "var(--faint)" },
  { tag: t.list, color: "var(--violet, var(--accent))", fontWeight: "700" },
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

const wiki = Decoration.mark({ class: "cm-wikilink" });
const WIKI = /\[\[[^\]\n]+\]\]/g;

/** [[Wiki links]] to other entries, in their own colour. */
const wikiLinks = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet;
    constructor(view: EditorView) {
      this.decorations = build(view);
    }
    update(u: ViewUpdate) {
      if (u.docChanged || u.viewportChanged) this.decorations = build(u.view);
    }
  },
  { decorations: (v) => v.decorations },
);

function build(view: EditorView): DecorationSet {
  const b = new RangeSetBuilder<Decoration>();
  for (const { from, to } of view.visibleRanges) {
    const text = view.state.doc.sliceString(from, to);
    for (const m of text.matchAll(WIKI)) b.add(from + m.index, from + m.index + m[0].length, wiki);
  }
  return b.finish();
}

/** Syntax highlighting for the body editor. */
export const markdownHighlight: Extension = [syntaxHighlighting(style), wikiLinks];
