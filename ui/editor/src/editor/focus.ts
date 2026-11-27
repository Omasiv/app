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

/**
 * Scrolls whichever box scrolls the page (the editor's own, or the entry page that holds the title
 * and the text together) so the caret's line sits at its vertical middle.
 */
/**
 * The box that really scrolls the text: the editor's own scroller or pane (a writing surface), or
 * the entry page that holds the title and text together. The first one with overflow wins.
 */
export function scrollBoxOf(view: EditorView): HTMLElement {
  const page = view.dom.closest<HTMLElement>(".pr-page-scroll");
  const pane = view.dom.closest<HTMLElement>(".pe-editor");
  const scrolls = (el: HTMLElement | null) => {
    if (!el) return false;
    const y = getComputedStyle(el).overflowY;
    return (y === "auto" || y === "scroll") && el.scrollHeight > el.clientHeight + 1;
  };
  for (const el of [view.scrollDOM, pane, page]) if (scrolls(el)) return el as HTMLElement;
  return page ?? view.scrollDOM;
}

function centre(view: EditorView, pos: number) {
  if (!view.dom.isConnected || pos > view.state.doc.length) return;
  const box = scrollBoxOf(view);
  const at = view.coordsAtPos(pos);
  if (!at) return;
  const r = box.getBoundingClientRect();
  box.scrollTop += (at.top + at.bottom) / 2 - (r.top + r.height / 2);
}

const plugin = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet;
    constructor(view: EditorView) {
      this.decorations = dimOthers(view);
      // Turning focus on centres the line you were on.
      const head = view.state.selection.main.head;
      setTimeout(() => centre(view, head), 0);
    }
    update(u: ViewUpdate) {
      if (u.docChanged || u.selectionSet) {
        this.decorations = dimOthers(u.view);
        // Typewriter scrolling: keep the line being written in the middle (after this update has finished).
        const view = u.view;
        const head = u.state.selection.main.head;
        setTimeout(() => centre(view, head), 0);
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
