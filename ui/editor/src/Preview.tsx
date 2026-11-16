import { useMemo } from "react";
import { renderMarkdown } from "./render";

/** The body as it will roughly look on the site. Always sanitised. */
export function Preview({ source }: { source: string }) {
  const html = useMemo(() => renderMarkdown(source), [source]);
  return <div className="pe-preview" aria-label="Preview" dangerouslySetInnerHTML={{ __html: html }} />;
}
