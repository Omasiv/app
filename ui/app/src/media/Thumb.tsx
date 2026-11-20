import { useEffect, useRef, useState, type ReactNode } from "react";
import type { Bridge, MediaItem } from "@pressroom/bridge";
import { splitName, mediaName } from "./mediaFacts";

const cache = new Map<string, string | null>();

/** The picture for an image, loaded when it scrolls into view. Anything else (or a failure) gets `fallback`. */
export function useThumb(bridge: Bridge, siteId: string, item: MediaItem) {
  const key = `${siteId}:${item.id}`;
  const box = useRef<HTMLElement>(null);
  const [src, setSrc] = useState<string | null | undefined>(() => (item.url && item.kind === "image" && /^https?:\/\//.test(item.url) ? item.url : cache.get(key)));
  useEffect(() => {
    if (src !== undefined || item.kind !== "image" || !item.exists || !box.current) return;
    let live = true;
    const load = () => {
      // The preview call wants an entry the file belongs to; any entry works for a site-root path.
      const ref = item.usage[0]?.entry ?? { collection: "", path: "index.md" };
      bridge.getMedia(siteId, ref, `/${item.path}`).then(
        (m) => { const url = `data:${m.mime};base64,${m.data}`; cache.set(key, url); live && setSrc(url); },
        () => { cache.set(key, null); live && setSrc(null); },
      );
    };
    if (typeof IntersectionObserver === "undefined") { load(); return () => { live = false; }; }
    const watch = new IntersectionObserver((hits) => { if (hits.some((h) => h.isIntersecting)) { watch.disconnect(); load(); } }, { rootMargin: "200px" });
    watch.observe(box.current);
    return () => { live = false; watch.disconnect(); };
  }, [bridge, siteId, item, key, src]);
  return { box, src };
}

export function Thumb({ bridge, siteId, item, fallback }: { bridge: Bridge; siteId: string; item: MediaItem; fallback: ReactNode }) {
  const { box, src } = useThumb(bridge, siteId, item);
  return (
    <span ref={box} className="md-thumb-box">
      {src ? <img src={src} alt="" loading="lazy" /> : fallback}
    </span>
  );
}

export function FileGlyph({ item }: { item: MediaItem }) {
  const ext = splitName(mediaName(item)).ext.slice(1).toUpperCase();
  return (
    <span className="md-glyph" aria-hidden="true">
      <svg viewBox="0 0 24 24"><path d="M6 3h9l4 4v14H6z" /><path d="M15 3v4h4" /></svg>
      {ext}
    </span>
  );
}
