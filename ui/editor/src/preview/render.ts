import { marked } from "marked";
import DOMPurify from "dompurify";

// Form controls and frames have no place in a preview; the rest of DOMPurify's
// defaults (no scripts, no event handlers, no javascript: URLs) apply.
const FORBID_TAGS = [
  "iframe",
  "frame",
  "object",
  "embed",
  "form",
  "input",
  "button",
  "textarea",
  "select",
  "style",
];

/** Markdown (GFM) to HTML that is safe to put in the page. */
export function renderMarkdown(src: string): string {
  const html = marked.parse(src, { gfm: true, async: false }) as string;
  return DOMPurify.sanitize(html, { FORBID_TAGS });
}
