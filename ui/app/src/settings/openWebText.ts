import { graphemes } from "../content/BlueskyDialog";

/** The cross-posting destinations that have a post text. */
export type CrossKind = "bluesky" | "fediverse";

/** Characters a post may have, per service. */
export const POST_LIMIT: Record<CrossKind, number> = { bluesky: 300, fediverse: 500 };

/** What a Mastodon-compatible server counts for every link, however long. */
const FEDIVERSE_LINK_CHARS = 23;

export interface TemplateFields {
  title: string;
  url: string;
  summary: string;
  tags: string[];
}

const hashtag = (tag: string) => {
  const word = [...tag].filter((c) => /[\p{L}\p{N}_]/u.test(c)).join("");
  return word ? `#${word}` : "";
};

/** Fills a post template ({title} {url} {summary} {tags}) and closes the gaps an empty value leaves. */
export function fillTemplate(template: string, f: TemplateFields): string {
  const tags = f.tags.map(hashtag).filter(Boolean).join(" ");
  const values: Record<string, string> = {
    title: f.title.trim(),
    summary: f.summary.trim(),
    tags,
    url: f.url,
  };
  // A function replacement keeps "$" in a title from being read as a pattern.
  return template
    .replace(/\{(title|summary|tags|url)\}/g, (_, k: string) => values[k])
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

/** How the service counts a post: Bluesky by graphemes with links in full, Mastodon by characters with links as 23. */
export function countPost(kind: CrossKind, text: string): number {
  if (kind === "bluesky") return graphemes(text);
  return [...text.replace(/https?:\/\/\S+/g, "x".repeat(FEDIVERSE_LINK_CHARS))].length;
}
