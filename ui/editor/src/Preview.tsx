import { useMemo, type MouseEvent } from "react";
import { renderMarkdown } from "./render";

export interface PreviewProps {
  source: string;
  /** Called with an http(s) link the user clicked. Links never navigate the app itself. */
  onLink?(url: string): void;
}

/** The body as it will roughly look on the site. Always sanitised. */
export function Preview({ source, onLink }: PreviewProps) {
  const html = useMemo(() => renderMarkdown(source), [source]);
  const click = (e: MouseEvent<HTMLDivElement>) => {
    const a = (e.target as Element).closest?.("a");
    if (!a) return;
    e.preventDefault();
    if (/^https?:\/\//i.test(a.getAttribute("href") ?? "")) onLink?.(a.href);
  };
  return <div className="pe-preview" aria-label="Preview" onClick={click} dangerouslySetInnerHTML={{ __html: html }} />;
}
