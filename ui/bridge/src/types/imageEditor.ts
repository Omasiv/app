/**
 * Desktop only: the image editor window (see desktop/imageeditor). The main window hands an image
 * over with open(); the editor window takes it with take() and sends its result back with finish().
 */
export interface EditorPayload {
  /** "stored": an image already in the site, found by itemId. "file": a file about to be added. */
  kind: "stored" | "file";
  siteId: string;
  /** Stored: the media item's id. */
  itemId?: string;
  /** Stored: the media target the item is in. */
  target?: string;
  /** Stored: the object-storage key, for an S3 item. */
  key?: string;
  name: string;
  mime: string;
  /** File: the bytes, base64. */
  data?: string;
}

export interface EditorResult {
  /** "saved": Save copy. "converted": Save and update. "used": Use edited image. */
  kind: "saved" | "converted" | "used";
  /** The media reference (saved) or the conversion result (converted), as the library receives them. */
  ref?: unknown;
  /** Used: the edited file, base64. */
  edited?: { name: string; mime: string; data: string };
}

export interface ImageEditorBridge {
  /** Hands an image to the editor window and opens it, or focuses it when it is open. */
  open(payload: EditorPayload): Promise<void>;
  /** The editor window's image. Rejects when nothing was handed over. */
  take(): Promise<EditorPayload>;
  /** Sends the editor's result to every window and closes the editor window. */
  finish(result: EditorResult): Promise<void>;
  /** Closes the editor window without a result. */
  close(): Promise<void>;
  /** Tells the app whether the editor holds unsaved edits. */
  setDirty(dirty: boolean): Promise<void>;
  /** Calls back with each result. Returns a function that stops listening. */
  onResult(callback: (result: EditorResult) => void): () => void;
}
