import { useCallback, useState } from "react";

/** How posts are set, kept on this device. */
export interface ReadingPrefs {
  /** Body text in px. */
  size: number;
  /** Line length. */
  width: "narrow" | "normal" | "wide";
  font: "serif" | "sans";
  /** Mark a post read when it opens, or once you reach its end. */
  markRead: "open" | "end";
}

export const READING_DEFAULTS: ReadingPrefs = {
  size: 17,
  width: "normal",
  font: "serif",
  markRead: "open",
};
export const MEASURE: Record<ReadingPrefs["width"], string> = {
  narrow: "58ch",
  normal: "68ch",
  wide: "84ch",
};

const KEY = "pr-reader-reading";

function load(): ReadingPrefs {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) ?? "null") as Partial<ReadingPrefs> | null;
    return { ...READING_DEFAULTS, ...(v ?? {}) };
  } catch {
    return READING_DEFAULTS;
  }
}

export function useReadingPrefs(): [ReadingPrefs, (p: Partial<ReadingPrefs>) => void] {
  const [prefs, setPrefs] = useState(load);
  const set = useCallback((p: Partial<ReadingPrefs>) => {
    setPrefs((cur) => {
      const next = { ...cur, ...p };
      try {
        localStorage.setItem(KEY, JSON.stringify(next));
      } catch {
        /* kept for this session only */
      }
      return next;
    });
  }, []);
  return [prefs, set];
}

/** Minutes to read `words`, at 230 a minute; 0 when too short to say. */
export const minutesOf = (words: number) =>
  words < 120 ? 0 : Math.max(1, Math.round(words / 230));
