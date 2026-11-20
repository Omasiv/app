import type { EntryRef } from "./content";

export interface ImageLocation {
  ref: EntryRef;
  bodyLine: number;
  /** Byte offset within the body line. */
  col: number;
  url: string;
}
export interface ImageFix {
  ref: EntryRef;
  bodyLine: number;
  col: number;
  old: string;
  new: string;
}
