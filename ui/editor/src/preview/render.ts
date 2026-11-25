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

// Task list boxes are inputs, which a preview forbids: draw them as spans instead.
marked.use({
  renderer: {
    checkbox({ checked }: { checked: boolean }) {
      return `<span class="pe-check" data-checked="${checked ? "true" : "false"}" aria-hidden="true"></span>`;
    },
  },
});

/** Markdown (GFM) to HTML that is safe to put in the page. */
export function renderMarkdown(src: string, opts: { captions?: boolean } = {}): string {
  const html = marked.parse(src, { gfm: true, async: false }) as string;
  const safe = DOMPurify.sanitize(html, { FORBID_TAGS });
  return opts.captions ? captionImages(safe) : safe;
}

/** An image's title is its hover text (xkcd's joke); with captions on it is also shown under it. */
function captionImages(html: string): string {
  return html.replace(
    /<img\b[^>]*\btitle="([^"]+)"[^>]*>/g,
    (img, title: string) =>
      `<figure class="pe-figure">${img}<figcaption>${title}</figcaption></figure>`,
  );
}
