import { readingStats } from "./stats";

export interface StatusLineProps {
  body: string;
  /** Shown after the counts, like "Saved to draft". */
  note?: string;
}

/** The editor's status line: word count and reading time. */
export function StatusLine({ body, note }: StatusLineProps) {
  const { words, minutes } = readingStats(body);
  const parts = [
    `${words.toLocaleString("en-US")} ${words === 1 ? "word" : "words"}`,
    `${minutes} min read`,
  ];
  if (note) parts.push(note);
  return (
    <p className="pe-status" role="status">
      {parts.join(" · ")}
    </p>
  );
}
