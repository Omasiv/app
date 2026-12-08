import { createContext, useContext, useEffect, useRef, type ReactNode } from "react";
import { useDirtyGuard } from "../shell/dirty";

/** The tab being edited tells the header whether it has unsaved changes and how to save them. */
export interface SaveState {
  dirty: boolean;
  busy: boolean;
  save(): void | Promise<void>;
  /** The pending changes, one line each, for the changes bar to list. */
  changes?: string[];
  /** Throws the pending changes away. Leave it out when a tab cannot.  */
  discard?(): void;
}
export const SaveContext = createContext<((s: SaveState | null) => void) | null>(null);

/** What an open collection editor puts in the header: where it is, and how to leave it. */
export interface EditorState {
  title: string;
  /** The folder path, or the hint for a new collection. */
  subtitle: string;
  doneLabel: string;
  back(): void;
  cancel(): void;
  done(): void;
}
export const EditorContext = createContext<((s: EditorState | null) => void) | null>(null);

/** Takes the page header while a collection editor is open, in place of the tabs and Save changes. */
export function useHeaderEditor(state: EditorState) {
  const set = useContext(EditorContext);
  const ref = useRef(state);
  ref.current = state;
  useEffect(() => {
    set?.({
      title: state.title,
      subtitle: state.subtitle,
      doneLabel: state.doneLabel,
      back: () => ref.current.back(),
      cancel: () => ref.current.cancel(),
      done: () => ref.current.done(),
    });
  }, [set, state.title, state.subtitle, state.doneLabel]);
  useEffect(() => () => set?.(null), [set]);
}

/** A tab's main action, shown as a primary icon button in the page header while the tab is shown. */
export interface HeaderAction {
  label: string;
  icon: ReactNode;
  onPress(): void;
}
export const ActionContext = createContext<((a: HeaderAction | null) => void) | null>(null);

/** Registers a tab's header action (or none, with null) while the tab is shown. */
export function useHeaderAction(action: HeaderAction | null) {
  const set = useContext(ActionContext);
  const ref = useRef(action);
  ref.current = action;
  const label = action?.label;
  const hasAction = action !== null;
  useEffect(() => {
    if (!hasAction || label === undefined) {
      set?.(null);
      return;
    }
    set?.({
      label,
      icon: ref.current?.icon,
      onPress: () => ref.current?.onPress(),
    });
    // Re-register only when the label or presence changes; the handler is read through the ref.
  }, [set, label, hasAction]);
  useEffect(() => () => set?.(null), [set]);
}

/** Registers a tab's save with the header's "Save changes" button while the tab is shown. */
export function useHeaderSave(state: SaveState) {
  const set = useContext(SaveContext);
  const ref = useRef(state);
  ref.current = state;
  const changesKey = JSON.stringify(state.changes ?? []);
  useEffect(() => {
    set?.({
      dirty: state.dirty,
      busy: state.busy,
      save: () => ref.current.save(),
      changes: ref.current.changes,
      discard: state.discard ? () => ref.current.discard?.() : undefined,
    });
    // The list is compared by its text, so a new array with the same lines does not re-register.
  }, [set, state.dirty, state.busy, changesKey, !!state.discard]);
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
