// RSS feed written by the app (Settings > Feed), v2. If you edit this file by hand, the app leaves it alone from then on.
const settings = {};

const esc = (s) =>
  String(s ?? "").replace(
    /[&<>"']/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&apos;" })[c],
  );

module.exports = class Feed {
  data() {
    return { permalink: "/feed.xml", eleventyExcludeFromCollections: true };
  }

  render(data) {
    // The site's root, including any folder it is served from (pathPrefix), with a trailing slash.
    const root = settings.siteUrl.replace(/\/?$/, "/");
    const inside = (p) =>
      settings.collections.some((c) => p.inputPath.replace(/^\.\//, "").startsWith(c.path + "/"));
    const items = data.collections.all
      .filter((p) => inside(p) && p.data.draft !== true && typeof p.url === "string")
      .sort((a, b) => b.date - a.date);
    const shown = settings.limit > 0 ? items.slice(0, settings.limit) : items;
    const body = shown
      .map((p) => {
        const link = new URL(p.url.replace(/^\//, ""), root).href;
        const text = settings.fullContent
          ? p.templateContent
          : (p.data.description ?? p.data.summary ?? "");
        return (
          "<item>" +
          "<title>" +
          esc(p.data.title ?? p.fileSlug) +
          "</title>" +
          "<link>" +
          esc(link) +
          "</link>" +
          "<guid>" +
          esc(link) +
          "</guid>" +
          "<pubDate>" +
          p.date.toUTCString() +
          "</pubDate>" +
          "<description>" +
          esc(text) +
          "</description>" +
          "</item>"
        );
      })
      .join("\n");
    return (
      '<?xml version="1.0" encoding="UTF-8"?>\n<rss version="2.0"><channel>' +
      "<title>" +
      esc(settings.title) +
      "</title><link>" +
      esc(root) +
      "</link><description>" +
      esc(settings.description) +
      "</description>\n" +
      body +
      "\n</channel></rss>\n"
    );
  }
};
