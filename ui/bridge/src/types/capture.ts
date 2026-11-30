/**
 * Desktop only: the capture hotkey (ADR 0076). A system-wide shortcut opens a small window that
 * saves a quick note to the Scratchpad. There is no default key: the person records one.
 */
export interface CaptureBridge {
  /** The capture key, or "" when none is set. */
  shortcut(): Promise<string>;
  /** Why the stored key could not be used, or "" when there is no problem. */
  problem(): Promise<string>;
  /** Makes accel the capture key. Rejects when the key is invalid or another app holds it. */
  setShortcut(accel: string): Promise<void>;
  /** Removes the capture key. */
  clearShortcut(): Promise<void>;
  /** Hides the capture window; its draft is kept. */
  hide(): Promise<void>;
  /** Tells the app a capture was saved to the Scratchpad. */
  saved(): Promise<void>;
  /** Tells the app whether the capture window holds unsaved text. */
  setDirty(dirty: boolean): Promise<void>;
  /** Calls back after a capture is saved. Returns a function that stops listening. */
  onScratchpadChanged(callback: () => void): () => void;
}
