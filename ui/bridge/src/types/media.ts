import type { DraftRef, EntryRef } from "./content";

export interface MediaUpload {
  entry: EntryRef;
  /** Entry.base as open. */
  base: string;
  /** The original file name. */
  name: string;
  /** The file's bytes, base64. */
  data: string;
  /** The media target (a field's media option); absent = the default. */
  media?: string;
}

export interface MediaRef {
  /** What to put in the page: a public path or an S3 URL. */
  url: string;
  /** Repository path; "" for S3. */
  path: string;
  /** Repo storage: the entry's draft after the image was committed (the entry's new base). */
  draft?: DraftRef;
  width: number;
  height: number;
  warnings?: string[];
}

export interface MediaData {
  mime: string;
  /** base64 */
  data: string;
}

/** One of a site's media targets, as seen on this device. */
export interface MediaTarget {
  name: string;
  default: boolean;
  storage: "repo" | "s3";
  input: string;
  output: string;
  bucket?: string;
  /** The endpoint the config names, if any. */
  endpoint?: string;
  inferred: boolean;
  /** S3: the storage identity used on this device; absent = none chosen yet. */
  boundTo?: string;
}
