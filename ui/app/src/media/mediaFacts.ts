import type { EditorPayload, MediaItem } from "@omasiv/bridge";

/** The file's name as written ("harbour.jpg"). */
export function mediaName(item: MediaItem): string {
  return (item.path || item.key || item.id).split("/").at(-1) ?? item.id;
}

/** What the image editor window needs to open a stored image: its id, target and key. */
export function storedEditPayload(siteId: string, item: MediaItem): EditorPayload {
  return {
    kind: "stored",
    siteId,
    itemId: item.id,
    target: item.source === "s3" ? item.targets[0] : undefined,
    key: item.key,
    name: mediaName(item),
    mime: "",
  };
}

/** A file from base64 bytes, as the image editor window hands them back. */
export function fileFromBase64(data: string, name: string, mime: string): File {
  const bin = atob(data);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return new File([bytes], name, { type: mime });
}

/** Name split so the extension always stays visible when the stem is cut short. */
export function splitName(name: string): { stem: string; ext: string } {
  const dot = name.lastIndexOf(".");
  return dot > 0 ? { stem: name.slice(0, dot), ext: name.slice(dot) } : { stem: name, ext: "" };
}

/** Health flags images over this (500 KB) too: they slow pages down. */
export const LARGE_BYTES = 500 * 1024;
export const isLarge = (item: MediaItem) =>
  item.kind === "image" && item.size !== null && item.size > LARGE_BYTES;

export const isDotfile = (item: MediaItem) => mediaName(item).startsWith(".");

export function formatSize(bytes: number | null): string {
  if (bytes === null) return "Size unknown";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(bytes < 10240 ? 1 : 0)} KB`;
  return `${(bytes / 1048576).toFixed(1)} MB`;
}

export function formatOf(item: MediaItem): string {
  const ext = splitName(mediaName(item)).ext.slice(1).toUpperCase();
  return ext === "JPG" ? "JPEG" : ext || "File";
}

export const folderOf = (item: MediaItem) =>
  (item.path || item.key || "").split("/").slice(0, -1).join("/");

/** The longest folder that holds every folder given, so browsing starts inside the shared part of the paths. */
export function commonFolder(folders: string[]): string {
  if (folders.length === 0) return "";
  const split = folders.map((f) => (f ? f.split("/") : []));
  const first = split[0];
  let n = 0;
  while (n < first.length && split.every((p) => p.length > n && p[n] === first[n])) n++;
  return first.slice(0, n).join("/");
}

export type KindTab = "all" | "image" | "video" | "document" | "other";
export const KIND_TABS: Array<[KindTab, string]> = [
  ["all", "All"],
  ["image", "Images"],
  ["video", "Video"],
  ["document", "Documents"],
  ["other", "Other"],
];

export function kindTab(item: MediaItem): Exclude<KindTab, "all"> {
  if (item.kind === "image" || item.kind === "video") return item.kind;
  if (
    item.kind === "document" ||
    /\.(pdf|docx?|xlsx?|pptx?|txt|md|epub|csv)$/i.test(mediaName(item))
  )
    return "document";
  return "other";
}

export type SortKey = "name" | "size" | "used" | "type" | "newest" | "listed";
export const SORTS: Array<[SortKey, string]> = [
  ["listed", "Default"],
  ["name", "Name"],
  ["size", "Size"],
  ["used", "Most used"],
  ["type", "Type"],
  ["newest", "Newest"],
];

/** Files with no date (older than this device's records, in a repository) always come last, whichever way the sort runs. */
const stamp = (i: MediaItem) => (i.modified ? Date.parse(i.modified) : NaN);

export function sortItems(items: MediaItem[], by: SortKey, oldestFirst = false): MediaItem[] {
  if (by === "listed") return items;
  const out = [...items];
  if (by === "newest") {
    const dir = oldestFirst ? 1 : -1;
    out.sort(
      (a, b) =>
        (Number.isNaN(stamp(a)) ? 1 : 0) - (Number.isNaN(stamp(b)) ? 1 : 0) ||
        dir * ((stamp(a) || 0) - (stamp(b) || 0)),
    );
    return out;
  }
  if (by === "name") out.sort((a, b) => mediaName(a).localeCompare(mediaName(b)));
  if (by === "size") out.sort((a, b) => (b.size ?? -1) - (a.size ?? -1));
  if (by === "type")
    out.sort(
      (a, b) => formatOf(a).localeCompare(formatOf(b)) || mediaName(a).localeCompare(mediaName(b)),
    );
  if (by === "used") out.sort((a, b) => b.usage.length - a.usage.length);
  return out;
}
