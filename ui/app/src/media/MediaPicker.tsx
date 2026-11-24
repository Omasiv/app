import { useEffect, useMemo, useState } from "react";
import {
  errorText,
  type Bridge,
  type MediaItem,
  type MediaTarget,
  type MediaTargetStatus,
} from "@pressroom/bridge";
import type { ImageChoice } from "@pressroom/editor";
import { FileGlyph, Thumb } from "./Thumb";
import { formatSize, mediaName } from "./mediaFacts";
import { relativeReference } from "./MediaGrid";
import { Busy } from "../loading";

const PAGES = 5;

interface MediaPickerProps {
  bridge: Bridge;
  siteId: string;
  /** Where the entry lives (or will), for images that have no public address and are pointed at relatively. */
  entryPath: string;
  draft?: string;
  attachment?: boolean;
  onPick(choice: ImageChoice): void;
  /** Leave the dialog for the computer's file picker. */
  onUpload(): void;
  onClose(): void;
}

// The Media page remembers which buckets you agreed to list whole; the same answer applies here.
const bucketKey = (siteId: string) => `pressroom.media.bucket.${siteId}`;
const readWide = (siteId: string): string[] => {
  try {
    return JSON.parse(localStorage.getItem(bucketKey(siteId)) ?? "[]") as string[];
  } catch {
    return [];
  }
};

/** The site's images with previews, from the repository and object storage, to put in the text; or upload a new one. */
export function MediaPicker({
  bridge,
  siteId,
  entryPath,
  draft,
  attachment,
  onPick,
  onUpload,
  onClose,
}: MediaPickerProps) {
  const [items, setItems] = useState<MediaItem[] | null>(null);
  const [statuses, setStatuses] = useState<MediaTargetStatus[]>([]);
  const [targets, setTargets] = useState<MediaTarget[]>([]);
  const [wide, setWide] = useState<string[]>(() => readWide(siteId));
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const [source, setSource] = useState("");

  useEffect(() => {
    let live = true;
    setItems(null);
    setError("");
    (async () => {
      try {
        const found: MediaItem[] = [];
        let cursor: string | undefined;
        let last: MediaTargetStatus[] = [];
        for (let i = 0; i < PAGES; i++) {
          const page = await bridge.listMedia(siteId, {
            kind: attachment ? "file" : "image",
            limit: 100,
            cursor,
            bucketWideTargets: wide,
          });
          found.push(...page.items);
          last = page.targetStatuses;
          cursor = page.nextCursor;
          if (!cursor) break;
        }
        const info = await bridge.mediaStatus(siteId).catch(() => [] as MediaTarget[]);
        if (live) {
          setItems(found);
          setStatuses(last);
          setTargets(info);
        }
      } catch (e) {
        if (live) setError(errorText(e));
      }
    })();
    return () => {
      live = false;
    };
  }, [bridge, siteId, wide, attachment]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const versionFor = (item: MediaItem) =>
    item.versions.find((v) => draft && v.draft === draft) ?? item.versions.find((v) => !v.draft);
  const unavailable = (item: MediaItem) =>
    !item.exists ||
    (item.source === "repo" ? !versionFor(item) || !!versionFor(item)?.deleted : !item.url);
  const targetOf = (item: MediaItem) => targets.find((t) => t.name === item.targets[0]);

  const shown = useMemo(() => {
    const q = query.toLowerCase().trim();
    return (items ?? []).filter(
      (i) =>
        !mediaName(i).startsWith(".") &&
        (!source || i.targets.includes(source)) &&
        (!q || mediaName(i).toLowerCase().includes(q)),
    );
  }, [items, query, source]);

  const pick = (item: MediaItem) =>
    onPick({
      name: mediaName(item),
      url: item.url ?? relativeReference(entryPath, item.path),
      alt: (versionFor(item)?.metadata ?? item.metadata).alt ?? undefined,
    });
  const listBucket = (target: string) => {
    const next = [...new Set([...wide, target])];
    try {
      localStorage.setItem(bucketKey(siteId), JSON.stringify(next));
    } catch {
      /* not remembered */
    }
    setWide(next);
  };
  const noun = attachment ? "attachment" : "image";
  const gaps = statuses.filter((s) => !s.complete);

  return (
    <div className="md-scrim">
      <div className="pr-dialog md-dialog md-picker" role="dialog" aria-labelledby="mp-h">
        <h3 id="mp-h">{attachment ? "Choose attachment" : "Add an image"}</h3>
        <div className="md-picker-bar">
          <input
            type="search"
            aria-label={attachment ? "Search attachments" : "Search images"}
            placeholder="Search by name"
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
          {targets.length > 1 && (
            <select aria-label="Source" value={source} onChange={(e) => setSource(e.target.value)}>
              <option value="">All sources</option>
              {targets.map((t) => (
                <option key={t.name} value={t.name}>
                  {t.name} ·{" "}
                  {t.storage === "s3"
                    ? `object storage${t.bucket ? ` (${t.bucket})` : ""}`
                    : "repository"}
                </option>
              ))}
            </select>
          )}
        </div>
        {error && (
          <p role="alert" className="pr-error">
            {error}
          </p>
        )}
        {gaps.map((g) => {
          const t = targets.find((x) => x.name === g.target);
          const optIn = g.reason === "bucket-wide listing requires opt-in";
          return (
            <p key={g.target} className="md-note warn">
              {g.target}
              {t?.bucket ? ` (bucket ${t.bucket})` : ""}:{" "}
              {optIn
                ? "this storage has no fixed folder, so listing it reads the whole bucket."
                : `its ${noun}s are not listed: ${g.reason}.`}
              {optIn && (
                <>
                  {" "}
                  <button type="button" className="md-link" onClick={() => listBucket(g.target)}>
                    List this bucket
                  </button>
                </>
              )}
            </p>
          );
        })}
        {items === null && !error && (
          <p role="status" className="md-hint">
            Loading {noun}s…
          </p>
        )}
        {items !== null && shown.length === 0 && (
          <p className="md-hint">
            {items.length === 0
              ? `No ${noun}s yet. Upload one to start.`
              : `No ${noun} matches that.`}
          </p>
        )}
        {shown.length > 0 && (
          <ul className="md-grid md-picker-grid" aria-label={attachment ? "Attachments" : "Images"}>
            {shown.map((item) => {
              const t = targetOf(item);
              const name = mediaName(item);
              return (
                <li key={item.id}>
                  <button
                    type="button"
                    className="md-tile"
                    aria-label={name}
                    disabled={unavailable(item)}
                    onClick={() => pick(item)}
                  >
                    <span className="md-th">
                      {unavailable(item) ? (
                        <FileGlyph item={item} />
                      ) : (
                        <Thumb
                          bridge={bridge}
                          siteId={siteId}
                          item={item}
                          revision={versionFor(item)?.rev}
                          fallback={<FileGlyph item={item} />}
                        />
                      )}
                      <span className="md-ov">
                        <span className="md-bd">
                          {item.source === "s3" ? "Object storage" : "Repository"}
                        </span>
                      </span>
                    </span>
                    <span className="md-tn">
                      <span className="a">{name}</span>
                    </span>
                    <span className="md-tm">
                      {formatSize(item.size)}
                      {item.source === "s3" && <> · {t?.bucket ?? item.targets[0]}</>}
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        )}
        <div className="md-dfoot">
          <button type="button" onClick={onUpload}>
            <Busy busy={!!attachment} busyLabel="Upload a file…" label="Upload a new image…" />
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </div>
    </div>
  );
}
