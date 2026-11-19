export const WORDS_PER_MINUTE = 200;

export interface ReadingStats {
  words: number;
  /** Reading time in whole minutes, at least 1. */
  minutes: number;
  /** Characters, not counting line breaks. */
  characters: number;
}

/** Words as the core counts them (runs of non-space), and the time to read them. */
export function readingStats(body: string): ReadingStats {
  const words = body.split(/\s+/).filter(Boolean).length;
  return {
    words,
    minutes: Math.max(1, Math.ceil(words / WORDS_PER_MINUTE)),
    characters: body.replace(/\r?\n/g, "").length,
  };
}
