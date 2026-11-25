/** Helpers for a podcast episode's text. */

const STAMP = /^(\s*(?:[-*+]\s+)?)(?:\*\*)?\(?((?:\d{1,2}:)?\d{1,2}:\d{2})\)?(?:\*\*)?(?=\s|$)/gm;

/** "1:02:03" -> 3723, "12:30" -> 750. */
export function stampSeconds(stamp: string): number {
  return stamp.split(":").reduce((t, p) => t * 60 + Number(p), 0);
}

/**
 * Show notes often list chapters as "12:30 Topic" lines. Each stamp at the start of a line becomes
 * a link to "#seek-<seconds>", which the Reader turns into a jump in the player.
 */
export function linkChapters(md: string): string {
  return md.replace(STAMP, (_m, lead: string, stamp: string) => {
    return `${lead}[${stamp}](#seek-${stampSeconds(stamp)})`;
  });
}

/** "#seek-750" -> 750; anything else -> null. */
export function seekOf(hash: string): number | null {
  const m = /^#seek-(\d+)$/.exec(hash);
  return m ? Number(m[1]) : null;
}

/** Pictures from older feeds come as http addresses, which the app page (https) blocks. */
export function upgradeImages(md: string): string {
  return md.replace(/(!\[[^\]]*\]\()http:\/\//gi, "$1https://");
}

/** A post's picture or cover over https, whatever the feed wrote. */
export const secure = (url: string): string => url.replace(/^http:\/\//i, "https://");
