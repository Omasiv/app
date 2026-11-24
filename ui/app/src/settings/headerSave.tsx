import { createContext, useContext, useEffect, useRef } from "react";
import { useDirtyGuard } from "../shell/dirty";

/** The tab being edited tells the header whether it has unsaved changes and how to save them. */
export interface SaveState {
  dirty: boolean;
  busy: boolean;
  save(): void | Promise<void>;
}
export const SaveContext = createContext<((s: SaveState | null) => void) | null>(null);

/** Registers a tab's save with the header's "Save changes" button while the tab is shown. */
export function useHeaderSave(state: SaveState) {
  const set = useContext(SaveContext);
  const ref = useRef(state);
  ref.current = state;
  useEffect(() => {
    set?.({ dirty: state.dirty, busy: state.busy, save: () => ref.current.save() });
  }, [set, state.dirty, state.busy]);
  useEffect(() => () => set?.(null), [set]);
  // Leaving the tab with unsaved changes asks first. These saves report problems on screen instead of
  // throwing, so "it worked" is the form no longer being dirty once the save has settled.
  useDirtyGuard("settings", {
    dirty: state.dirty,
    label: "these settings",
    save: async () => {
      await ref.current.save();
      await new Promise((r) => setTimeout(r, 0));
      return !ref.current.dirty;
    },
  });
}
