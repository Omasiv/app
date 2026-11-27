import { useEffect, useMemo, useRef, type MouseEvent } from "react";
import { renderMarkdown } from "./render";

export interface PreviewProps {
  source: string;
  /** Called with an http(s) link the user clicked. Links never navigate the app itself. */
  onLink?(url: string): void;
  /** A relative Markdown destination, for documents whose links live inside the app. */
  onRelativeLink?(path: string): void;
  /** A link to a place in the page ("#seek-90"): the caller decides what it means. */
  onAnchor?(hash: string): void;
  /** Show an image's title (its hover text) as a caption under it. */
  captions?: boolean;
  /** Render as a flat, full-height writing page rather than a boxed preview card. */
  writingSurface?: boolean;
  /** An image outside a link was clicked: its address and alt text (to show it larger). */
  onImage?(src: string, alt: string, title: string): void;
  /** A displayable URL for an image src that is not http(s) (e.g. a data: URL), or undefined. */
  resolveImage?(src: string): Promise<string | undefined>;
}

const loadsItself = (src: string) => /^(https?:)?\/\//i.test(src) || src.startsWith("data:");

/** The body as it will roughly look on the site. Always sanitised. */
export function Preview({
  source,
  onLink,
  onRelativeLink,
  onAnchor,
  captions,
  writingSurface = false,
  onImage,
  resolveImage,
}: PreviewProps) {
  const html = useMemo(() => renderMarkdown(source, { captions }), [source, captions]);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!resolveImage || !box.current) return;
    let live = true;
    const imgs = Array.from(box.current.querySelectorAll("img")).flatMap((img) => {
      // A run cut short leaves the source in data-src.
      const src = img.dataset.src ?? img.getAttribute("src") ?? "";
      if (!src || loadsItself(src)) return [];
      if (!img.dataset.src) {
        img.removeAttribute("src"); // the app's own origin would answer it wrongly
        img.dataset.src = src;
      }
      return [{ img, src }];
    });
    // Typing re-renders the preview: wait for a pause before asking for images.
    const timer = setTimeout(
      () => {
        for (const { img, src } of imgs)
          resolveImage(src).then(
            (u) => live && u && img.setAttribute("src", u),
            () => {},
          );
      },
      imgs.length ? 150 : 0,
    );
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [html, resolveImage]);
  const click = (e: MouseEvent<HTMLDivElement>) => {
    const target = e.target as Element;
    const a = target.closest?.("a");
    if (!a) {
      if (onImage && target instanceof HTMLImageElement && target.src) {
        onImage(target.currentSrc || target.src, target.alt, target.title);
      }
      return;
    }
    e.preventDefault();
    const href = a.getAttribute("href") ?? "";
    if (/^https?:\/\//i.test(href)) onLink?.(a.href);
    else if (href && !href.startsWith("#")) onRelativeLink?.(href);
    else if (href.startsWith("#")) onAnchor?.(href);
  };
  return (
    <div
      ref={box}
      className={`pe-preview${writingSurface ? " pe-preview-writing" : ""}`}
      aria-label="Preview"
      onClick={click}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
