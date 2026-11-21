/**
 * Turns a build log line into highlighted pieces. Colours the build tool wrote (ANSI codes) are kept; plain
 * text gets a few cheap cues: a whole line for errors, warnings, successes and commands, then paths, URLs,
 * durations and versions inside it. Pure, so it is tested without a screen.
 */
export type LogTone =
  | "err"
  | "warn"
  | "ok"
  | "cmd"
  | "step"
  | "dim"
  | "red"
  | "green"
  | "yellow"
  | "blue"
  | "magenta"
  | "cyan";
export type LogKind = LogTone | "url" | "path" | "time" | "num" | "bold";
export interface LogPiece {
  text: string;
  kinds: LogKind[];
}
export interface LogLine {
  pieces: LogPiece[];
  tone?: LogTone;
}

// eslint-disable-next-line no-control-regex
const ANSI = /\u001b\[([0-9;]*)m/g;
// eslint-disable-next-line no-control-regex
const OTHER_ESC = /\u001b\[[0-9;?]*[A-Za-ln-z]/g;
const COLORS: Record<number, LogTone> = {
  31: "red",
  32: "green",
  33: "yellow",
  34: "blue",
  35: "magenta",
  36: "cyan",
  90: "dim",
  91: "red",
  92: "green",
  93: "yellow",
  94: "blue",
  95: "magenta",
  96: "cyan",
};

const ERR =
  /\b(error|err!|failed|failure|fatal|exception|cannot find|not found|unhandled|✘|✗|×)\b|^\s*(error|ERR_|ELIFECYCLE)/i;
const WARN = /\b(warn(ing)?|deprecated)\b/i;
const OK = /(✓|✔|\bsuccess(ful(ly)?)?\b|\bdone\b|\bcompleted?\b|\bdeployed\b|\bpublished\b)/i;
const CMD =
  /^\s*(\$|>|❯|#!)\s+\S|^\s*(Executing user command|Running build command|Executing user deploy command):/i;
const STEP =
  /^\s*(cloning|initializing|installing|building|finished|success:|validating|uploading|deploying|build command completed|found)\b/i;

const INLINE =
  /(https?:\/\/[^\s)"'<>]+)|((?:\.{0,2}\/)?(?:[\w@.-]+\/)+[\w@.-]+\.[a-z0-9]{1,6}\b)|(\b\d+(?:\.\d+)?\s?(?:ms|s|sec|seconds|min|kB|KB|MB|GB|kb)\b)|(\bv?\d+\.\d+\.\d+(?:-[\w.]+)?\b)/g;

/** Text with no colour codes, cut into URLs, paths, durations and versions. */
function inline(text: string, base: LogKind[]): LogPiece[] {
  const out: LogPiece[] = [];
  let at = 0;
  for (const m of text.matchAll(INLINE)) {
    const i = m.index ?? 0;
    if (i > at) out.push({ text: text.slice(at, i), kinds: base });
    out.push({
      text: m[0],
      kinds: [...base, m[1] ? "url" : m[2] ? "path" : m[3] ? "time" : "num"],
    });
    at = i + m[0].length;
  }
  if (at < text.length) out.push({ text: text.slice(at), kinds: base });
  return out;
}

export function highlightLine(raw: string): LogLine {
  const line = raw.replace(/\r$/, "").replace(OTHER_ESC, "");
  if (!line.includes("\u001b[")) {
    const tone: LogTone | undefined = ERR.test(line)
      ? "err"
      : WARN.test(line)
        ? "warn"
        : CMD.test(line)
          ? "cmd"
          : OK.test(line)
            ? "ok"
            : STEP.test(line)
              ? "step"
              : undefined;
    // A coloured line keeps its words plain; the cues inside it still help.
    return { pieces: inline(line, []), ...(tone ? { tone } : {}) };
  }
  // The tool coloured it: follow its colours, and a red or yellow run marks the line.
  const pieces: LogPiece[] = [];
  let kinds: LogKind[] = [];
  let at = 0;
  let tone: LogTone | undefined;
  for (const m of line.matchAll(ANSI)) {
    const i = m.index ?? 0;
    if (i > at) pieces.push({ text: line.slice(at, i), kinds });
    at = i + m[0].length;
    for (const code of (m[1] || "0").split(";").map(Number)) {
      if (code === 0) kinds = [];
      else if (code === 1) kinds = [...kinds.filter((k) => k !== "bold"), "bold"];
      else if (code === 2) kinds = [...kinds.filter((k) => k !== "dim"), "dim"];
      else if (code === 39)
        kinds = kinds.filter((k) => !(Object.values(COLORS) as string[]).includes(k));
      else if (COLORS[code]) {
        kinds = [
          ...kinds.filter((k) => !(Object.values(COLORS) as string[]).includes(k)),
          COLORS[code]!,
        ];
        if (COLORS[code] === "red") tone ??= "err";
        if (COLORS[code] === "yellow") tone ??= "warn";
      }
    }
  }
  if (at < line.length) pieces.push({ text: line.slice(at), kinds });
  return { pieces: pieces.filter((p) => p.text), ...(tone ? { tone } : {}) };
}

/** The first line a reader should look at: the first error line, with its position. */
export function firstError(lines: string[]): { index: number; text: string } | null {
  for (let i = 0; i < lines.length; i++) {
    if (highlightLine(lines[i]!).tone === "err")
      return { index: i, text: lines[i]!.replace(/\u001b\[[0-9;?]*[A-Za-z]/g, "").trim() };
  }
  return null;
}
