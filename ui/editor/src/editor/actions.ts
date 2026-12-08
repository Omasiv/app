import { createElement, type ComponentType } from "react";
import type { EditorView } from "@codemirror/view";
import type { EditorState } from "@codemirror/state";
import { syntaxTree } from "@codemirror/language";
import { createIcon, type IconProps } from "@omasiv/components";
import { insertCodeBlock, insertLink, toggleLinePrefix, toggleWrap } from "./format";

/** An icon with one 24×24 path: the editor's format icons are drawn this way. */
const glyph = (d: string): ComponentType<IconProps> =>
  createIcon("EditIcon", createElement("path", { d }));

/** One thing the selection toolbar or the context menu can do to the text. */
export interface EditAction {
  id: string;
  label: string;
  /** Shown beside it in the menu, e.g. "⌘B". */
  keys?: string;
  /** The action's icon, for the selection toolbar and the menu. */
  icon?: ComponentType<IconProps>;
  run(view: EditorView): void;
}

const mac = typeof navigator !== "undefined" && /Mac|iPhone|iPad/.test(navigator.platform);
const mod = mac ? "⌘" : "Ctrl+";

export const inline: EditAction[] = [
  {
    id: "bold",
    label: "Bold",
    keys: `${mod}B`,
    icon: glyph("M7 5h6a3.5 3.5 0 0 1 0 7H7zM7 12h7a3.5 3.5 0 0 1 0 7H7z"),
    run: (v) => toggleWrap(v, "**"),
  },
  {
    id: "italic",
    label: "Italic",
    keys: `${mod}I`,
    icon: glyph("M11 5h6M7 19h6M14 5l-4 14"),
    run: (v) => toggleWrap(v, "*"),
  },
  {
    id: "strike",
    label: "Strikethrough",
    icon: glyph("M5 12h14M16 7a4 3 0 0 0-4-2c-2.5 0-4 1.3-4 3M8 17a4 3 0 0 0 4 2c2.5 0 4-1.3 4-3"),
    run: (v) => toggleWrap(v, "~~"),
  },
  {
    id: "code",
    label: "Inline code",
    icon: glyph("M9 8l-4 4 4 4M15 8l4 4-4 4"),
    run: (v) => toggleWrap(v, "`"),
  },
  {
    id: "link",
    label: "Link",
    icon: glyph(
      "M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1",
    ),
    run: (v) => insertLink(v),
  },
];

export const blocks: EditAction[] = [
  {
    id: "h2",
    label: "Heading",
    icon: glyph("M6 5v14M18 5v14M6 12h12"),
    run: (v) => toggleLinePrefix(v, "## "),
  },
  {
    id: "h3",
    label: "Subheading",
    icon: glyph(
      "M4 6v12M11 6v12M4 12h7M15 9.5h4l-2 2.5c1.5 0 2.5.6 2.5 1.8S18 16 16.5 16c-.8 0-1.4-.3-1.8-.8",
    ),
    run: (v) => toggleLinePrefix(v, "### "),
  },
  {
    id: "quote",
    label: "Quote",
    icon: glyph("M7 7h4v4c0 3-2 5-4 6M15 7h4v4c0 3-2 5-4 6"),
    run: (v) => toggleLinePrefix(v, "> "),
  },
  {
    id: "list",
    label: "Bulleted list",
    icon: glyph("M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01"),
    run: (v) => toggleLinePrefix(v, "- "),
  },
  {
    id: "olist",
    label: "Numbered list",
    icon: glyph("M10 6h10M10 12h10M10 18h10M3.5 5.5L5 4.5v4M3.5 14.5h2l-2 2.5h2"),
    run: (v) => toggleLinePrefix(v, "1. "),
  },
  {
    id: "task",
    label: "Task list",
    icon: glyph("M3.5 5.5h6v6h-6zM4.5 8.5l1.2 1.2 2.3-2.4M12.5 8.5h8M12.5 15.5h8M3.5 17.5h6"),
    run: (v) => toggleLinePrefix(v, "- [ ] "),
  },
  {
    id: "codeblock",
    label: "Code block",
    icon: glyph("M3.5 5h17v14h-17zM9 9l-2.5 3L9 15M15 9l2.5 3L15 15"),
    run: (v) => insertCodeBlock(v),
  },
];

const selected = (v: EditorView) => {
  const { from, to } = v.state.selection.main;
  return v.state.doc.sliceString(from, to);
};

/** Cut, copy, paste and select all, through the system clipboard. */
export const clipboard: EditAction[] = [
  {
    id: "cut",
    label: "Cut",
    keys: `${mod}X`,
    run: (v) => {
      const text = selected(v);
      if (!text) return;
      void navigator.clipboard?.writeText(text).then(() => {
        v.dispatch(v.state.replaceSelection(""));
        v.focus();
      });
    },
  },
  {
    id: "copy",
    label: "Copy",
    keys: `${mod}C`,
    run: (v) => {
      const text = selected(v);
      if (text) void navigator.clipboard?.writeText(text);
      v.focus();
    },
  },
  {
    id: "paste",
    label: "Paste",
    keys: `${mod}V`,
    run: (v) => {
      void navigator.clipboard?.readText().then(
        (text) => {
          if (text) v.dispatch(v.state.replaceSelection(text));
          v.focus();
        },
        () => v.focus(),
      );
    },
  },
  {
    id: "select-all",
    label: "Select all",
    keys: `${mod}A`,
    run: (v) => {
      v.dispatch({ selection: { anchor: 0, head: v.state.doc.length } });
      v.focus();
    },
  },
];

type SyntaxNode = ReturnType<ReturnType<typeof syntaxTree>["resolveInner"]>;

/** Which actions' formatting the selection already has (ids as in the lists above). */
export function activeFormats(state: EditorState): Set<string> {
  const on = new Set<string>();
  const { from, to, empty } = state.selection.main;
  const tree = syntaxTree(state);
  // Inside a selection, look from its first character; at a cursor, from the character before.
  const probes = empty ? [from] : [from, Math.max(from, to - 1)];
  const seen: Set<string>[] = probes.map((pos) => {
    const names = new Set<string>();
    for (let n: SyntaxNode | null = tree.resolveInner(pos, empty ? -1 : 1); n; n = n.parent)
      names.add(n.name);
    // A cursor right before a fence or a marker still counts for blocks on its line.
    for (let n: SyntaxNode | null = tree.resolveInner(pos, 1); n; n = n.parent) names.add(n.name);
    return names;
  });
  // On only when every probed end is inside it, so half-bold selections don't light Bold.
  const all = (name: string) => seen.every((s) => s.has(name));
  if (all("StrongEmphasis")) on.add("bold");
  if (all("Emphasis")) on.add("italic");
  if (all("Strikethrough")) on.add("strike");
  if (all("InlineCode")) on.add("code");
  if (all("Link")) on.add("link");
  if (all("ATXHeading2") || all("SetextHeading2")) on.add("h2");
  if (all("ATXHeading3")) on.add("h3");
  if (all("Blockquote")) on.add("quote");
  if (all("FencedCode") || all("CodeBlock")) on.add("codeblock");
  if (all("Task")) on.add("task");
  else if (all("BulletList")) on.add("list");
  if (all("OrderedList")) on.add("olist");
  return on;
}
