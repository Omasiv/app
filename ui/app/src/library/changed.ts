/** Fired on window whenever this app changes the Library, so other open screens can read it again. */
export const LIBRARY_CHANGED = "pr-library-changed";

export function libraryChanged(): void {
  window.dispatchEvent(new Event(LIBRARY_CHANGED));
}

/** Asks the Save-to-Library dialog to open (the Library's "Save a link" field, the palette). */
export const OPEN_QUICK_SAVE = "pr-open-quick-save";

export function openQuickSave(): void {
  window.dispatchEvent(new Event(OPEN_QUICK_SAVE));
}
