import type { EditorView } from "@codemirror/view";
import { insertCodeBlock, insertLink, toggleLinePrefix, toggleWrap } from "./format";

/** One thing the selection toolbar or the context menu can do to the text. */
export interface EditAction {
  id: string;
  label: string;
  /** Shown beside it in the menu, e.g. "⌘B". */
  keys?: string;
  /** An icon path (24×24), for the selection toolbar. */
  icon?: string;
  run(view: EditorView): void;
}

const mac = typeof navigator !== "undefined" && /Mac|iPhone|iPad/.test(navigator.platform);
const mod = mac ? "⌘" : "Ctrl+";

export const inline: EditAction[] = [
  {
    id: "bold",
    label: "Bold",
    keys: `${mod}B`,
    icon: "M7 5h6a3.5 3.5 0 0 1 0 7H7zM7 12h7a3.5 3.5 0 0 1 0 7H7z",
    run: (v) => toggleWrap(v, "**"),
  },
  {
    id: "italic",
    label: "Italic",
    keys: `${mod}I`,
    icon: "M11 5h6M7 19h6M14 5l-4 14",
    run: (v) => toggleWrap(v, "*"),
  },
  {
    id: "strike",
    label: "Strikethrough",
    icon: "M5 12h14M16 7a4 3 0 0 0-4-2c-2.5 0-4 1.3-4 3M8 17a4 3 0 0 0 4 2c2.5 0 4-1.3 4-3",
    run: (v) => toggleWrap(v, "~~"),
  },
  {
    id: "code",
    label: "Inline code",
    icon: "M9 8l-4 4 4 4M15 8l4 4-4 4",
    run: (v) => toggleWrap(v, "`"),
  },
  {
    id: "link",
    label: "Link",
    icon: "M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1",
    run: (v) => insertLink(v),
  },
];

export const blocks: EditAction[] = [
  {
    id: "h2",
    label: "Heading",
    icon: "M6 5v14M18 5v14M6 12h12",
    run: (v) => toggleLinePrefix(v, "## "),
  },
  { id: "h3", label: "Subheading", run: (v) => toggleLinePrefix(v, "### ") },
  {
    id: "quote",
    label: "Quote",
    icon: "M7 7h4v4c0 3-2 5-4 6M15 7h4v4c0 3-2 5-4 6",
    run: (v) => toggleLinePrefix(v, "> "),
  },
  {
    id: "list",
    label: "Bulleted list",
    icon: "M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01",
    run: (v) => toggleLinePrefix(v, "- "),
  },
  { id: "olist", label: "Numbered list", run: (v) => toggleLinePrefix(v, "1. ") },
  { id: "task", label: "Task list", run: (v) => toggleLinePrefix(v, "- [ ] ") },
  { id: "codeblock", label: "Code block", run: (v) => insertCodeBlock(v) },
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
