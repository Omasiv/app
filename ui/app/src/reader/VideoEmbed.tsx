import { PosterButton } from "@pressroom/components";
import { Icon } from "./icons";

/** The video id of a YouTube watch or share link, or "". */
export function youtubeId(url: string): string {
  try {
    const u = new URL(url);
    const host = u.hostname.replace(/^(www|m)\./, "");
    if (host === "youtu.be") return u.pathname.slice(1).split("/")[0] ?? "";
    if (host === "youtube.com" || host === "youtube-nocookie.com") {
      if (u.pathname === "/watch") return u.searchParams.get("v") ?? "";
      const m = u.pathname.match(/^\/(?:shorts|embed|live)\/([\w-]+)/);
      if (m) return m[1]!;
    }
  } catch {
    /* not an address */
  }
  return "";
}

/**
 * The post's text without the thumbnail link a video feed starts with and the "Watch on" link it
 * ends with: the poster and a button show those.
 */
export const withoutVideoChrome = (md: string): string =>
  md
    .replace(/^\[!\[[^\]]*\]\([^)]*\)\]\([^)]*\)\s*/, "")
    .replace(/\s*\[Watch on [^\]]*\]\([^)]*\)\s*$/, "");

/**
 * A video post's picture with a play button. YouTube refuses to play inside the desktop shell (its
 * player needs the page to be served from an https address), so pressing play opens the video in
 * the browser. Nothing is fetched from the video site beyond the thumbnail.
 */
export function VideoEmbed({
  id,
  title,
  onOpen,
}: {
  id: string;
  title: string;
  /** Opens the video on its own site. */
  onOpen(): void;
}) {
  return (
    <figure className="rd-video">
      <PosterButton
        image={`https://i.ytimg.com/vi/${id}/hqdefault.jpg`}
        label={`Watch ${title} on YouTube`}
        onPress={onOpen}
        badge={<Icon name="play" />}
      />
    </figure>
  );
}
