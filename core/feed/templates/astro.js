// RSS feed written by the app (Settings > Feed), v2. If you edit this file by hand, the app leaves it alone from then on.
import { getCollection } from "astro:content";

export const prerender = true;

const settings = {};

const esc = (s) =>
  String(s ?? "").replace(
    /[&<>"']/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&apos;" })[c],
  );

export async function GET(context) {
  // The site's root, including any folder it is served from (base), with a trailing slash.
  const root = String(settings.siteUrl || context.site).replace(/\/?$/, "/");
  const items = [];
  for (const c of settings.collections) {
    const entries = await getCollection(c.name, (e) => e.data.draft !== true);
    for (const e of entries) {
      const slug = e.slug ?? e.id.replace(/\.mdx?$/, "").replace(/\/index$/, "");
      const date = c.date && e.data[c.date] ? new Date(e.data[c.date]) : null;
      items.push({
        title: e.data.title ?? slug,
        link: new URL(c.url.replaceAll("{slug}", slug).replace(/^\//, ""), root).href,
        date: date && !isNaN(date) ? date : null,
        summary: e.data.description ?? e.data.summary ?? "",
        html: e.rendered?.html,
      });
    }
  }
  items.sort((a, b) => (b.date ?? 0) - (a.date ?? 0));
  const shown = settings.limit > 0 ? items.slice(0, settings.limit) : items;
  const body = shown
    .map(
      (i) =>
        "<item>" +
        "<title>" +
        esc(i.title) +
        "</title>" +
        "<link>" +
        esc(i.link) +
        "</link>" +
        "<guid>" +
        esc(i.link) +
        "</guid>" +
        (i.date ? "<pubDate>" + i.date.toUTCString() + "</pubDate>" : "") +
        "<description>" +
        esc(settings.fullContent && i.html ? i.html : i.summary) +
        "</description>" +
        "</item>",
    )
    .join("\n");
  const xml =
    '<?xml version="1.0" encoding="UTF-8"?>\n<rss version="2.0"><channel>' +
    "<title>" +
    esc(settings.title) +
    "</title><link>" +
    esc(root) +
    "</link><description>" +
    esc(settings.description) +
    "</description>\n" +
    body +
    "\n</channel></rss>\n";
  return new Response(xml, { headers: { "Content-Type": "application/rss+xml; charset=utf-8" } });
}
