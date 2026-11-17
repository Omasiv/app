import { useEffect, useMemo, useRef, type MouseEvent } from "react";
import { renderMarkdown } from "./render";

export interface PreviewProps {
  source: string;
  /** Called with an http(s) link the user clicked. Links never navigate the app itself. */
  onLink?(url: string): void;
  /** A displayable URL for an image src that is not http(s) (e.g. a data: URL), or undefined. */
  resolveImage?(src: string): Promise<string | undefined>;
}

const loadsItself = (src: string) => /^(https?:)?\/\//i.test(src) || src.startsWith("data:");

/** The body as it will roughly look on the site. Always sanitised. */
export function Preview({ source, onLink, resolveImage }: PreviewProps) {
  const html = useMemo(() => renderMarkdown(source), [source]);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!resolveImage || !box.current) return;
    let live = true;
    for (const img of Array.from(box.current.querySelectorAll("img"))) {
      const src = img.getAttribute("src") ?? "";
      if (!src || loadsItself(src)) continue;
      img.removeAttribute("src"); // the app's own origin would answer it wrongly
      img.dataset.src = src;
      resolveImage(src).then((u) => live && u && img.setAttribute("src", u), () => {});
    }
    return () => {
      live = false;
    };
  }, [html, resolveImage]);
  const click = (e: MouseEvent<HTMLDivElement>) => {
    const a = (e.target as Element).closest?.("a");
    if (!a) return;
    e.preventDefault();
    if (/^https?:\/\//i.test(a.getAttribute("href") ?? "")) onLink?.(a.href);
  };
  return <div ref={box} className="pe-preview" aria-label="Preview" onClick={click} dangerouslySetInnerHTML={{ __html: html }} />;
}
