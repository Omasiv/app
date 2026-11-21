import type { Collection } from "@pressroom/bridge";
import type { NavIconName } from "@pressroom/components";

// Words in a collection's name or label that say what it holds. The first icon whose words match wins.
const BY_WORD: Array<[NavIconName, string[]]> = [
  [
    "pen",
    [
      "write",
      "writing",
      "blog",
      "post",
      "article",
      "essay",
      "journal",
      "news",
      "story",
      "stories",
      "column",
      "newsletter",
    ],
  ],
  [
    "briefcase",
    ["work", "job", "career", "experience", "portfolio", "client", "case", "employment"],
  ],
  ["folder", ["project", "app", "product", "side"]],
  ["note", ["note", "memo", "idea", "scratch", "thought", "til", "fragment"]],
  ["clock", ["now", "today", "update", "changelog", "log", "timeline", "history", "uses"]],
  [
    "library",
    ["reference", "bookmark", "reading", "saved", "favorite", "favourite", "library", "read"],
  ],
  ["link", ["link", "resource", "website", "site", "directory"]],
  [
    "person",
    [
      "author",
      "people",
      "person",
      "team",
      "speaker",
      "member",
      "about",
      "bio",
      "staff",
      "contributor",
    ],
  ],
  ["calendar", ["event", "talk", "schedule", "meetup", "conference", "workshop", "appearance"]],
  [
    "book",
    ["doc", "guide", "tutorial", "course", "wiki", "handbook", "learn", "lesson", "manual", "page"],
  ],
  ["media", ["gallery", "photo", "image", "art", "picture", "design", "illustration"]],
  ["code", ["code", "snippet", "recipe", "script", "plugin", "package", "library"]],
  ["quote", ["testimonial", "quote", "review", "feedback", "praise"]],
  ["tag", ["tag", "category", "topic", "taxonomy"]],
];

/** "Projects" and "project" are the same word. */
const stem = (w: string) =>
  w.length > 3 && w.endsWith("ies")
    ? `${w.slice(0, -3)}y`
    : w.length > 3 && w.endsWith("s") && !w.endsWith("ss")
      ? w.slice(0, -1)
      : w;

const words = (s: string) =>
  s
    .toLowerCase()
    .split(/[^a-z]+/)
    .filter(Boolean)
    .map(stem);

/** The icons a collection can be given in pressroom.yml, in the order the editor shows them. */
export const COLLECTION_ICONS: NavIconName[] = [
  "doc",
  "pen",
  "folder",
  "briefcase",
  "note",
  "clock",
  "library",
  "link",
  "person",
  "calendar",
  "book",
  "media",
  "code",
  "quote",
  "tag",
  "feed",
  "site",
];

/**
 * An icon for a collection: the one it names, else one from what it is called and, failing that, what its
 * entries are made of: dated ones read as writing, image-led ones as pictures.
 */
export function collectionIcon(
  c: Pick<Collection, "name" | "label" | "fields"> & { icon?: string },
): NavIconName {
  if (c.icon && (COLLECTION_ICONS as string[]).includes(c.icon)) return c.icon as NavIconName;
  const have = new Set([...words(c.name), ...words(c.label ?? "")]);
  for (const [icon, list] of BY_WORD) {
    if (list.some((w) => have.has(stem(w)))) return icon;
  }
  const types = new Set(c.fields.map((f) => f.type));
  const names = new Set(c.fields.map((f) => f.name.toLowerCase()));
  if (types.has("date") || types.has("datetime")) return "pen";
  if (types.has("image") && !types.has("markdown")) return "media";
  if (names.has("url") || names.has("link")) return "link";
  return "doc";
}
