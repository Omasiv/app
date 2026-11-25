/** What the player remembers on this device: the speed you like and where you stopped in each episode. */
const SPEED = "pr-reader-audio-speed";
const SPOTS = "pr-reader-audio-spots";
const KEEP = 60;

export const SPEEDS = [0.75, 1, 1.25, 1.5, 1.75, 2];

export function loadSpeed(): number {
  const n = Number(localStorage.getItem(SPEED));
  return SPEEDS.includes(n) ? n : 1;
}
export function saveSpeed(n: number): void {
  try {
    localStorage.setItem(SPEED, String(n));
  } catch {
    /* kept for this session only */
  }
}

type Spots = Record<string, { at: number; saved: number }>;
function spots(): Spots {
  try {
    return JSON.parse(localStorage.getItem(SPOTS) ?? "{}") as Spots;
  } catch {
    return {};
  }
}

/** Where you stopped in this file, in seconds; 0 = at the start. */
export function loadSpot(url: string): number {
  return spots()[url]?.at ?? 0;
}

/** Remembers a position. Near the start or the end it forgets instead: nothing to resume. */
export function saveSpot(url: string, at: number, length: number): void {
  const all = spots();
  if (at < 10 || (length > 0 && at > length - 15)) delete all[url];
  else all[url] = { at: Math.floor(at), saved: Date.now() };
  const newest = Object.entries(all)
    .sort((a, b) => b[1].saved - a[1].saved)
    .slice(0, KEEP);
  try {
    localStorage.setItem(SPOTS, JSON.stringify(Object.fromEntries(newest)));
  } catch {
    /* kept for this session only */
  }
}
