import type { DraftRef, EntryRef } from "./content";

export interface MediaUpload {
  attachment?: boolean;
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

/** An image added from the Media library, which belongs to no entry. */
export interface MediaFileUpload {
  attachment?: boolean;
  /** The original file name. */
  name: string;
  /** The file's bytes, base64. */
  data: string;
  /** The media target; absent = the default. */
  media?: string;
  /** A subfolder of the target's folder, like "2026/travel" (repository storage). */
  folder?: string;
}

/** New bytes for a file already in a media folder. */
export interface MediaReplace {
  path: string;
  /** The file's bytes, base64. */
  data: string;
}

/** A background that is not one flat colour (fills transparency and canvas padding). */
export type ImageGradient =
  /** angle in degrees as in CSS: 0 is bottom to top, 90 left to right. */
  | { kind: "linear"; angle: number; stops: { color: string; pos: number }[] }
  | {
      kind: "radial";
      center?: "middle" | "top" | "corner";
      stops: { color: string; pos: number }[];
    }
  /** four #rrggbb corners: top left, top right, bottom left, bottom right. */
  | { kind: "mesh"; colors: [string, string, string, string] };

export type ImageFormat = "jpeg" | "png" | "webp" | "avif";

/** What to do to an image: rotate, flip, crop, resize, put it on a canvas, fill a background, then encode. */
export interface ImageEditOps {
  /** Clockwise degrees. */
  rotate?: 0 | 90 | 180 | 270;
  flipH?: boolean;
  flipV?: boolean;
  /** In pixels of the image after rotating and flipping. */
  crop?: { x: number; y: number; w: number; h: number };
  /** Resize to this width, keeping the aspect; never larger than the original. */
  width?: number;
  /** With `width`: resize to exactly width × height (the aspect may change); each side capped at the original. */
  height?: number;
  /** Both set: centre the image on a canvas this size (scaled down to fit). */
  canvasW?: number;
  canvasH?: number;
  /** Gap between the canvas edge and the picture: 0-40, a percent of the canvas's shorter side. */
  inset?: number;
  /** Corner radius of the canvas, 0-50 as a percent of its shorter side. */
  outerRadius?: number;
  /** Corner radius of the picture, 0-50 as a percent of its shorter side. */
  innerRadius?: number;
  /** #rrggbb: fills transparency and canvas padding. */
  background?: string;
  /** Replaces `background`; set one or the other. */
  gradient?: ImageGradient;
  format: ImageFormat;
  /** 1-100 for JPEG, WebP and AVIF. */
  quality?: number;
  lossless?: boolean;
}

export interface ImageEdit {
  target?: string;
  key?: string;
  original?: boolean;
  /** A repository media path. */
  path: string;
  edit: ImageEditOps;
}

/** What an edit would produce. */
export interface ImagePreview {
  mime: string;
  /** ".webp", ".jpg" and so on, for naming the result. */
  ext: string;
  /** base64 */
  data: string;
  width: number;
  height: number;
  /** Bytes of the result and of the file being edited. */
  size: number;
  originalSize: number;
}

/** What converting an image and updating its entries did. */
export interface ConvertResult {
  /** The new file, saved next to the original (which is kept). */
  media: MediaRef;
  /** Entries now pointing at the new file, each as a draft to publish. */
  drafts: DraftRef[];
  /** Entries that use the original but already have a draft, so were left alone. */
  skipped: EntryRef[];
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

export interface MediaQuery {
  target?: string;
  kind?: string;
  cursor?: string;
  limit?: number;
  bucketWideTargets?: string[];
  disabledS3Targets?: string[];
}

export interface MediaVersion {
  deleted?: boolean;
  metadata?: MediaMetadata | null;
  metadataBase?: string;
  metadataOwner?: string;
  rev: string;
  draft?: string;
}

export interface MediaFocalPoint {
  x: number;
  y: number;
}

export interface MediaMetadata {
  alt: string | null;
  focal: MediaFocalPoint | null;
}

export interface MediaMetadataEdit {
  id: string;
  base: string;
  owner?: string;
  metadata: MediaMetadata;
}

export interface MediaItem {
  id: string;
  source: string;
  path: string;
  key?: string;
  url?: string;
  exists: boolean;
  targets: string[];
  kind: string;
  size: number | null;
  lfs?: string;
  versions: MediaVersion[];
  usage: { entry: EntryRef; version: MediaVersion }[];
  metadata: MediaMetadata;
  metadataBase: string;
  metadataOwner?: string;
  /** When the file last changed (ISO). Object storage says so itself; a repository file only has a date if this device uploaded, replaced or edited it. */
  modified?: string;
}

export interface MediaTargetStatus {
  target: string;
  complete: boolean;
  reason?: string;
}

export interface MediaPage {
  items: MediaItem[];
  nextCursor?: string;
  targetStatuses: MediaTargetStatus[];
  usageIncomplete: boolean;
}
