/** Fired on window whenever this app changes the Library, so other open screens can read it again. */
export const LIBRARY_CHANGED = "pr-library-changed";

export function libraryChanged(): void {
  window.dispatchEvent(new Event(LIBRARY_CHANGED));
}
