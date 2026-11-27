/** The parts of a node a label is made from. */
export interface LabelSource {
  key: string;
  type: string;
  title: string;
  note: string;
  url: string;
}

/** Digits, dates, times and bare scheme stubs say nothing: "083014", "2024-01-05", "https". */
const junk = (s: string) => {
  const t = s.trim();
  return t.length < 2 || /^[\d\s:._\-/]+$/.test(t) || /^https?:?\/*…?\.*$/i.test(t);
};

const firstWords = (s: string, n = 5) => s.trim().split(/\s+/).slice(0, n).join(" ");

/** "example.com/blog/post" for a web address: the domain and a short tail of the path. */
export function urlLabel(raw: string): string | null {
  try {
    const u = new URL(raw.trim());
    if (!/^https?:$/.test(u.protocol)) return null;
    const host = u.hostname.replace(/^www\./, "");
    const path = u.pathname.replace(/\/+$/, "");
    if (path.length <= 1) return host;
    const tail = path.length > 18 ? `…${path.slice(-16)}` : path;
    return `${host}${tail}`;
  } catch {
    return null;
  }
}

/** A readable name from an entry's file: "2024-01-05-hello-world.md" gives "hello world". */
function slugLabel(key: string): string {
  const path = key.split(":").slice(2).join(":") || key.split(":").slice(1).join(":");
  const base = path.split("/").pop() ?? "";
  const name = base
    .replace(/\.[a-z0-9]+$/i, "")
    .replace(/^\d{4}-\d{2}-\d{2}[-_ ]?/, "")
    .replace(/^\d+[-_ ]/, "")
    .replace(/[-_]+/g, " ")
    .trim();
  return name;
}

/**
 * The text a node shows. The title when it says something; else the first words of its note,
 * else a name from the entry's file, else (for a link) its domain and path. A title that is a
 * bare id, a timestamp or "https…" is never shown when something better exists.
 */
export function nodeLabel(n: LabelSource): string {
  if (n.type === "url" || /^https?:\/\//i.test(n.title.trim())) {
    const fromUrl = urlLabel(n.url || n.title);
    if (fromUrl) return fromUrl;
  }
  if (!junk(n.title)) return n.title.trim();
  if (!junk(n.note)) return firstWords(n.note);
  if (n.type === "entry") {
    const slug = slugLabel(n.key);
    if (!junk(slug)) return slug;
  }
  if (n.url) {
    const fromUrl = urlLabel(n.url);
    if (fromUrl) return fromUrl;
  }
  return n.title.trim() || n.key;
}
