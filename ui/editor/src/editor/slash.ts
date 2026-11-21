import {
  autocompletion,
  type Completion,
  type CompletionContext,
  type CompletionResult,
} from "@codemirror/autocomplete";
import { syntaxTree } from "@codemirror/language";
import type { Extension } from "@codemirror/state";
import type { EditorView } from "@codemirror/view";

/** What the host editor can do beyond plain text. */
export interface SlashHost {
  /** Opens the computer's file picker; absent when images are not taken. */
  upload?(): void;
  /** Opens the app's media dialog (existing images, then upload); absent = "Media" goes straight to upload. */
  pickMedia?(): void;
  /** Opens the reference picker; absent without saved items. */
  reference?(): void;
}

interface Command {
  name: string;
  detail: string;
  keywords: string;
  /** Text to put where "/query" was; "|" marks where the cursor goes. */
  text?: string;
  run?(host: SlashHost): void;
  available?(host: SlashHost): boolean;
}

export const COMMANDS: Command[] = [
  { name: "Heading 1", detail: "#", keywords: "h1 title", text: "# |" },
  { name: "Heading 2", detail: "##", keywords: "h2 section", text: "## |" },
  { name: "Heading 3", detail: "###", keywords: "h3 subsection", text: "### |" },
  { name: "Bullet list", detail: "-", keywords: "ul unordered list", text: "- |" },
  { name: "Numbered list", detail: "1.", keywords: "ol ordered list", text: "1. |" },
  { name: "To-do list", detail: "[ ]", keywords: "task checkbox todo", text: "- [ ] |" },
  { name: "Quote", detail: ">", keywords: "blockquote", text: "> |" },
  { name: "Code block", detail: "```", keywords: "fence pre", text: "```\n|\n```" },
  { name: "Divider", detail: "---", keywords: "rule hr line", text: "---\n|" },
  { name: "Link", detail: "[ ]( )", keywords: "url anchor", text: "[|](url)" },
  {
    name: "Table",
    detail: "| |",
    keywords: "grid columns",
    text: "| Column | Column |\n| --- | --- |\n| |  |",
  },
  {
    name: "Media",
    detail: "images",
    keywords: "image picture photo upload library",
    available: (h) => !!h.upload || !!h.pickMedia,
    run: (h) => (h.pickMedia ?? h.upload)?.(),
  },
  {
    name: "Reference",
    detail: "saved",
    keywords: "saved item quote",
    run: (h) => h.reference?.(),
    available: (h) => !!h.reference,
  },
];

/** Commands whose name or keywords start with what was typed after the slash. */
export function matchCommands(query: string, host: SlashHost): Command[] {
  const q = query.toLowerCase().trim();
  return COMMANDS.filter(
    (c) =>
      (!c.available || c.available(host)) &&
      (!q ||
        `${c.name} ${c.keywords}`
          .toLowerCase()
          .split(/\s+/)
          .some((w) => w.startsWith(q)) ||
        c.name.toLowerCase().startsWith(q)),
  );
}

function apply(view: EditorView, c: Command, from: number, to: number, host: SlashHost) {
  if (c.run) {
    view.dispatch({ changes: { from, to, insert: "" }, selection: { anchor: from } });
    c.run(host);
    return;
  }
  const raw = c.text ?? "";
  const mark = raw.indexOf("|");
  const insert = raw.replace("|", "");
  const at = mark < 0 ? insert.length : mark;
  // Link and table put a selectable address or cell where the cursor goes.
  view.dispatch({ changes: { from, to, insert }, selection: { anchor: from + at } });
}

/** A "/" at the start of a line opens a menu of blocks to insert; it never opens inside code. */
export function slashMenu(host: () => SlashHost): Extension {
  const source = (
    context: CompletionContext,
  ): CompletionResult | null | Promise<CompletionResult | null> => {
    const word = context.matchBefore(/\/[^\n]*$/);
    if (!word) return null;
    const line = context.state.doc.lineAt(word.from);
    if (context.state.sliceDoc(line.from, word.from).trim() !== "") return null;
    const inCode = syntaxTree(context.state).resolveInner(word.from, 1).name.includes("Code");
    if (inCode) return null;
    const h = host();
    const options: Completion[] = matchCommands(word.text.slice(1), h).map((c) => ({
      label: c.name,
      detail: c.detail,
      apply: (view, _c, from, to) => apply(view, c, from, to, h),
    }));
    if (options.length === 0) return null;
    // We filter by name and keywords ourselves, so every typed character asks again.
    return { from: word.from, options, filter: false };
  };
  return autocompletion({ override: [source], icons: false, activateOnTyping: true });
}
