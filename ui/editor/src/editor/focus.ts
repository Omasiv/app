import { Compartment, RangeSetBuilder, type Extension } from "@codemirror/state";
import {
  Decoration,
  EditorView,
  ViewPlugin,
  type DecorationSet,
  type ViewUpdate,
} from "@codemirror/view";

const dim = Decoration.line({ class: "cm-dim" });

/** Lines outside the paragraph the cursor is in (the run of non-blank lines around it) get dimmed. */
function dimOthers(view: EditorView): DecorationSet {
  const { doc } = view.state;
  const at = doc.lineAt(view.state.selection.main.head).number;
  const blank = (n: number) => doc.line(n).text.trim() === "";
  let from = at;
  let to = at;
  if (!blank(at)) {
    while (from > 1 && !blank(from - 1)) from--;
    while (to < doc.lines && !blank(to + 1)) to++;
  }
  const b = new RangeSetBuilder<Decoration>();
  for (let n = 1; n <= doc.lines; n++) {
    if (n < from || n > to) b.add(doc.line(n).from, doc.line(n).from, dim);
  }
  return b.finish();
}

const plugin = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet;
    constructor(view: EditorView) {
      this.decorations = dimOthers(view);
    }
    update(u: ViewUpdate) {
      if (u.docChanged || u.selectionSet) {
        this.decorations = dimOthers(u.view);
        // Typewriter scrolling: keep the line being written in the middle (after this update has finished).
        const view = u.view;
        const head = u.state.selection.main.head;
        setTimeout(() => {
          if (view.dom.isConnected && head <= view.state.doc.length)
            view.dispatch({ effects: EditorView.scrollIntoView(head, { y: "center" }) });
        }, 0);
      }
    }
  },
  { decorations: (v) => v.decorations },
);

/** Compartment holding the focus-writing extension; empty until turned on. */
export const focusCompartment = new Compartment();

/** Dims everything but the current paragraph and keeps the cursor line centred. */
export function focusWriting(on: boolean): Extension {
  return on ? [plugin] : [];
}
