import type { Line } from "@codemirror/state";
import type { EditorView } from "@codemirror/view";

/** Wraps the selection in a marker ("**"), or takes the marker off when it is already there. With no selection, adds the pair and puts the cursor between. */
export function toggleWrap(view: EditorView, marker: string): void {
  const { from, to } = view.state.selection.main;
  const doc = view.state.doc;
  const n = marker.length;
  const before = doc.sliceString(Math.max(0, from - n), from);
  const after = doc.sliceString(to, Math.min(doc.length, to + n));
  if (before === marker && after === marker) {
    view.dispatch({
      changes: [
        { from: from - n, to: from },
        { from: to, to: to + n },
      ],
      selection: { anchor: from - n, head: to - n },
    });
  } else {
    const text = doc.sliceString(from, to);
    view.dispatch({
      changes: { from, to, insert: marker + text + marker },
      selection: { anchor: from + n, head: from + n + text.length },
    });
  }
  view.focus();
}

/** Puts a prefix ("## ", "- ", "> ") at the start of each selected line, or takes it off when every line has it. */
export function toggleLinePrefix(view: EditorView, prefix: string): void {
  const doc = view.state.doc;
  const { from, to } = view.state.selection.main;
  const first = doc.lineAt(from).number;
  const last = doc.lineAt(to).number;
  const lines: Line[] = [];
  for (let i = first; i <= last; i++) lines.push(doc.line(i));
  const all = lines.every((l) => l.text.startsWith(prefix));
  view.dispatch({
    changes: lines.map((l) =>
      all ? { from: l.from, to: l.from + prefix.length } : { from: l.from, insert: prefix },
    ),
  });
  view.focus();
}

/** Makes the selection a link and selects the address to type over. */
export function insertLink(view: EditorView): void {
  const { from, to } = view.state.selection.main;
  const text = view.state.doc.sliceString(from, to) || "text";
  const insert = `[${text}](url)`;
  const start = from + text.length + 3;
  view.dispatch({ changes: { from, to, insert }, selection: { anchor: start, head: start + 3 } });
  view.focus();
}

/** Fences the selected lines as a code block (or an empty one at the cursor), cursor after the opening fence. */
export function insertCodeBlock(view: EditorView): void {
  const doc = view.state.doc;
  const { from, to } = view.state.selection.main;
  const a = doc.lineAt(from);
  const b = doc.lineAt(to);
  const body = doc.sliceString(a.from, b.to);
  const insert = "```\n" + body + "\n```";
  view.dispatch({
    changes: { from: a.from, to: b.to, insert },
    selection: { anchor: a.from + 3 },
  });
  view.focus();
}
