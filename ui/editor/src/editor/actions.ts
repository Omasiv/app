import type { ComponentType } from "react";
import type { EditorView } from "@codemirror/view";
import type { EditorState } from "@codemirror/state";
import { syntaxTree } from "@codemirror/language";
import {
  Bold,
  Code,
  Heading1,
  Heading2,
  Italic,
  Link,
  List,
  ListOrdered,
  ListTodo,
  Quote,
  SquareCode,
  Strikethrough,
  type LucideIcon,
} from "lucide-react";
import { liftLucide, type IconProps } from "@omasiv/components";
import { insertCodeBlock, insertLink, toggleLinePrefix, toggleWrap } from "./format";

/** A format action's icon: the lucide glyph for it, at the editor's icon size. */
const glyph = (name: string, Icon: LucideIcon): ComponentType<IconProps> => liftLucide(name, Icon);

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
    icon: glyph("BoldIcon", Bold),
    run: (v) => toggleWrap(v, "**"),
  },
  {
    id: "italic",
    label: "Italic",
    keys: `${mod}I`,
    icon: glyph("ItalicIcon", Italic),
    run: (v) => toggleWrap(v, "*"),
  },
  {
    id: "strike",
    label: "Strikethrough",
    icon: glyph("StrikeIcon", Strikethrough),
    run: (v) => toggleWrap(v, "~~"),
  },
  {
    id: "code",
    label: "Inline code",
    icon: glyph("CodeIcon", Code),
    run: (v) => toggleWrap(v, "`"),
  },
  {
    id: "link",
    label: "Link",
    icon: glyph("LinkIcon", Link),
    run: (v) => insertLink(v),
  },
];

export const blocks: EditAction[] = [
  {
    id: "h2",
    label: "Heading",
    icon: glyph("HeadingIcon", Heading1),
    run: (v) => toggleLinePrefix(v, "## "),
  },
  {
    id: "h3",
    label: "Subheading",
    icon: glyph("SubheadingIcon", Heading2),
    run: (v) => toggleLinePrefix(v, "### "),
  },
  {
    id: "quote",
    label: "Quote",
    icon: glyph("QuoteIcon", Quote),
    run: (v) => toggleLinePrefix(v, "> "),
  },
  {
    id: "list",
    label: "Bulleted list",
    icon: glyph("BulletedIcon", List),
    run: (v) => toggleLinePrefix(v, "- "),
  },
  {
    id: "olist",
    label: "Numbered list",
    icon: glyph("NumberedIcon", ListOrdered),
    run: (v) => toggleLinePrefix(v, "1. "),
  },
  {
    id: "task",
    label: "Task list",
    icon: glyph("TaskIcon", ListTodo),
    run: (v) => toggleLinePrefix(v, "- [ ] "),
  },
  {
    id: "codeblock",
    label: "Code block",
    icon: glyph("CodeBlockIcon", SquareCode),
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
