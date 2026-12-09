import { EDITOR_PREF_DEFAULTS, type EditorPrefs } from "../editor/editorPrefs";
import { readingStats } from "./stats";

export interface StatusLineProps {
  body: string;
  /** Shown after the counts, like "Saved to draft". */
  note?: string;
  /** Which counts show: the editor's settings choose them. The defaults when the host has none. */
  prefs?: EditorPrefs;
}

/** The editor's status line: word count and reading time. */
export function StatusLine({ body, note, prefs = EDITOR_PREF_DEFAULTS }: StatusLineProps) {
  const { words, minutes } = readingStats(body);
  const parts: string[] = [];
  if (prefs.showWords) {
    parts.push(`${words.toLocaleString("en-US")} ${words === 1 ? "word" : "words"}`);
  }
  if (prefs.showReadingTime) parts.push(`${minutes} min read`);
  if (note) parts.push(note);
  return (
    <p className="pe-status" role="status">
      {parts.join(" · ")}
    </p>
  );
}
