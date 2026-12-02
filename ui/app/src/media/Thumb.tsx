import { useEffect, useRef, useState, type ReactNode } from "react";
import { FileIcon, FolderIcon } from "@omasiv/components";
import type { Bridge, MediaItem } from "@omasiv/bridge";
import { splitName, mediaName } from "./mediaFacts";

const cache = new Map<string, string>();
const pending = new Map<string, Promise<string>>();
const maxPDFSize = 20 << 20;

export const isPDF = (item: MediaItem) => /\.pdf$/i.test(mediaName(item));

/** Load a thumbnail as its tile approaches the viewport. */
export function useThumb(bridge: Bridge, siteId: string, item: MediaItem, revision?: string) {
  const version =
    revision ??
    (item.versions.find((v) => !v.draft && !v.deleted) ?? item.versions.find((v) => !v.deleted))
      ?.rev ??
    "";
  const key = JSON.stringify([siteId, item.id, version, item.modified, item.size]);
  const box = useRef<HTMLElement>(null);
  const [result, setResult] = useState<{ key: string; url: string | null }>();
  const direct =
    item.kind === "image" && item.url && /^https?:\/\//.test(item.url) ? item.url : undefined;
  const src = direct ?? (result?.key === key ? result.url : cache.get(key));
  const pdf = isPDF(item) && !item.lfs && (item.size == null || item.size <= maxPDFSize);
  const target = item.source === "s3" ? item.targets[0] : "";
  const name = item.source === "s3" ? item.key : item.path;
  const ref = item.usage[0]?.entry;
  useEffect(() => {
    if (src !== undefined || !item.exists || !box.current) return;
    if (item.kind !== "image" && (!pdf || !bridge.pdfThumbnail || !name || target === undefined))
      return;
    let live = true;
    const load = () => {
      let request = pending.get(key);
      if (!request) {
        const data =
          item.kind === "image"
            ? bridge.getMedia(siteId, ref ?? { collection: "", path: "index.md" }, `/${item.path}`)
            : bridge.pdfThumbnail!(siteId, target!, name!, version);
        request = data
          .then((m) => {
            const url = `data:${m.mime};base64,${m.data}`;
            if (cache.size >= 128) {
              const oldest = cache.keys().next().value;
              if (oldest !== undefined) cache.delete(oldest);
            }
            cache.set(key, url);
            return url;
          })
          .finally(() => pending.delete(key));
        pending.set(key, request);
      }
      void request.then(
        (url) => {
          if (live) setResult({ key, url });
        },
        () => {
          if (live) setResult({ key, url: null });
        },
      );
    };
    if (typeof IntersectionObserver === "undefined") {
      load();
      return () => {
        live = false;
      };
    }
    const watch = new IntersectionObserver(
      (hits) => {
        if (hits.some((h) => h.isIntersecting)) {
          watch.disconnect();
          load();
        }
      },
      { rootMargin: "200px" },
    );
    watch.observe(box.current);
    return () => {
      live = false;
      watch.disconnect();
    };
  }, [
    bridge,
    siteId,
    item.exists,
    item.kind,
    item.path,
    key,
    src,
    pdf,
    target,
    name,
    version,
    ref,
  ]);
  return { box, src };
}

export function Thumb({
  bridge,
  siteId,
  item,
  fallback,
  revision,
}: {
  bridge: Bridge;
  siteId: string;
  item: MediaItem;
  fallback: ReactNode;
  revision?: string;
}) {
  const { box, src } = useThumb(bridge, siteId, item, revision);
  return (
    <span ref={box} className="md-thumb-box">
      {src ? <img src={src} alt="" loading="lazy" /> : fallback}
    </span>
  );
}

export function FolderGlyph() {
  return (
    <span className="md-glyph md-folder-glyph" aria-hidden="true">
      <FolderIcon />
    </span>
  );
}

export function FileGlyph({ item }: { item: MediaItem }) {
  const ext = splitName(mediaName(item)).ext.slice(1).toUpperCase();
  return (
    <span className="md-glyph" aria-hidden="true">
      <FileIcon />
      {ext}
    </span>
  );
}
