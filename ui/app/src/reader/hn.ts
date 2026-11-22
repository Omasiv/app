/** A Hacker News story as hnrss.org writes it into a post's body. */
export interface HNStory {
  article: string;
  comments: string;
  points?: number;
  count?: number;
}

const decode = (s: string) => s.replace(/&amp;/g, "&").replace(/&#x2F;|&#47;/g, "/");
const strip = (s: string) => decode(s.replace(/<[^>]*>/g, " ")).replace(/\s+/g, " ");

/** The story's links and counts, or null when the body is not an hnrss one. */
export function parseHN(body: string): HNStory | null {
  // Links come from the raw body (an href or the visible text), the counts from its text.
  const raw = decode(body);
  const comments = raw.match(
    /Comments URL:[\s\S]*?(https?:\/\/news\.ycombinator\.com\/item\?id=\d+)/i,
  )?.[1];
  if (!comments) return null;
  // A URL ends at a space, a quote, a tag or Markdown's brackets: the body may be HTML or Markdown.
  const article = raw.match(/Article URL:[\s\S]*?(https?:\/\/[^\s"'<>()[\]]+)/i)?.[1] ?? comments;
  const t = strip(body);
  const num = (re: RegExp) => {
    const m = t.match(re)?.[1];
    return m === undefined ? undefined : Number(m);
  };
  return {
    article,
    comments,
    points: num(/Points:\s*(\d+)/i),
    count: num(/#\s*Comments:\s*(\d+)/i),
  };
}
