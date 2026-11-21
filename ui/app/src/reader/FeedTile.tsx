import { Icon } from "./icons";

const COLORS = [
  "#2f6f5e",
  "#3451b2",
  "#a3420b",
  "#7a3e8f",
  "#2252b8",
  "#0e7490",
  "#4d7c0f",
  "#b45309",
  "#be185d",
  "#6d28d9",
];

export const feedInitials = (title: string): string => {
  const words = title
    .replace(/^@/, "")
    .split(/[\s.]+/)
    .filter(Boolean);
  const two = words.length > 1 ? words[0]![0]! + words[1]![0]! : (words[0] ?? "?").slice(0, 2);
  return two.toUpperCase();
};

export const feedColor = (title: string): string => {
  let h = 0;
  for (const ch of title) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return COLORS[h % COLORS.length]!;
};

/** A feed's colour tile with its initials; the colour comes from its name, so it is the same everywhere. */
/** Where a feed comes from, in words (for a tooltip or screen reader). */
export const kindLabel = (kind: string): string =>
  kind === "bluesky" ? "Bluesky" : kind === "standard-site" ? "Standard.site" : "RSS";

/** Where a feed comes from, as an icon with the name as its tooltip. */
export function KindIcon({ kind }: { kind: string }) {
  const name = kind === "bluesky" ? "bluesky" : kind === "standard-site" ? "standard" : "rss";
  return (
    <span
      className="rd-kind"
      title={kindLabel(kind)}
      role="img"
      aria-label={`Source: ${kindLabel(kind)}`}
    >
      <Icon name={name} />
    </span>
  );
}

export function FeedTile({ title }: { title: string }) {
  return (
    <span className="ctl-ftile" style={{ background: feedColor(title) }} aria-hidden="true">
      {feedInitials(title)}
    </span>
  );
}
