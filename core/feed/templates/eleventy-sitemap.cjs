// Sitemap written by the app (Settings > SEO), v1. If you edit this file by hand, the app leaves it alone from then on.
const settings = {};

const esc = (s) =>
  String(s ?? "").replace(
    /[&<>"']/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&apos;" })[c],
  );

module.exports = class Sitemap {
  data() {
    return { permalink: "/sitemap.xml", eleventyExcludeFromCollections: true };
  }

  render(data) {
    // The site's root, including any folder it is served from (pathPrefix), with a trailing slash.
    const root = settings.siteUrl.replace(/\/?$/, "/");
    const pages = data.collections.all.filter(
      (p) => p.data.draft !== true && typeof p.url === "string" && p.url.endsWith("/"),
    );
    const urls = pages
      .map(
        (p) =>
          "<url><loc>" +
          esc(new URL(p.url.replace(/^\//, ""), root).href) +
          "</loc><lastmod>" +
          p.date.toISOString().slice(0, 10) +
          "</lastmod></url>",
      )
      .join("\n");
    return (
      '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n' +
      urls +
      "\n</urlset>\n"
    );
  }
};
