import { StateEffect, StateField, type Extension } from "@codemirror/state";
import { Decoration, EditorView } from "@codemirror/view";

const flash = StateEffect.define<number | null>();
const field = StateField.define({
  create: () => Decoration.none,
  update(deco, tr) {
    deco = deco.map(tr.changes);
    for (const e of tr.effects) {
      if (e.is(flash)) {
        deco =
          e.value === null
            ? Decoration.none
            : Decoration.set([Decoration.line({ class: "pe-flash" }).range(e.value)]);
      }
    }
    return deco;
  },
  provide: (f) => EditorView.decorations.from(f),
});

/** A line that was just jumped to glows for a moment, so the eye finds it. */
export const lineFlash: Extension = field;

/** Flashes the line starting at `at`, and clears it again after the glow. */
export function flashLine(view: EditorView, at: number, ms = 1800) {
  view.dispatch({ effects: flash.of(null) });
  view.dispatch({ effects: flash.of(at) });
  setTimeout(() => {
    try {
      view.dispatch({ effects: flash.of(null) });
    } catch {
      /* the editor was torn down meanwhile */
    }
  }, ms);
}
