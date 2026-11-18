export type LineOp = { kind: "same" | "add" | "del"; text: string } | { kind: "gap"; text: string };

/** Longest common subsequence is only worked out up to this many cell comparisons; beyond it the middle is shown replaced. */
const LCS_LIMIT = 4_000_000;
const CONTEXT = 2;

const split = (s: string): string[] => {
  const t = s.replace(/\r\n/g, "\n").replace(/\n$/, "");
  return t === "" ? [] : t.split("\n");
};

/** Edit script for the lines left after the shared start and end are cut off. */
function middle(a: string[], b: string[]): LineOp[] {
  const out: LineOp[] = [];
  if (a.length * b.length > LCS_LIMIT) {
    for (const t of a) out.push({ kind: "del", text: t });
    for (const t of b) out.push({ kind: "add", text: t });
    return out;
  }
  // lcs[i][j]: length of the longest common subsequence of a[i..] and b[j..].
  const w = b.length + 1;
  const lcs = new Uint32Array((a.length + 1) * w);
  for (let i = a.length - 1; i >= 0; i--) {
    for (let j = b.length - 1; j >= 0; j--) {
      lcs[i * w + j] = a[i] === b[j] ? lcs[(i + 1) * w + j + 1] + 1 : Math.max(lcs[(i + 1) * w + j], lcs[i * w + j + 1]);
    }
  }
  let i = 0;
  let j = 0;
  while (i < a.length && j < b.length) {
    if (a[i] === b[j]) {
      out.push({ kind: "same", text: a[i] });
      i++;
      j++;
    } else if (lcs[(i + 1) * w + j] >= lcs[i * w + j + 1]) out.push({ kind: "del", text: a[i++] });
    else out.push({ kind: "add", text: b[j++] });
  }
  while (i < a.length) out.push({ kind: "del", text: a[i++] });
  while (j < b.length) out.push({ kind: "add", text: b[j++] });
  return out;
}

/**
 * What changed between two texts, line by line: deletions, additions, and two
 * lines of unchanged context around them. A longer unchanged run becomes one
 * "gap" row. Line endings and a final newline do not count. Identical texts give [].
 */
export function diffLines(before: string, after: string): LineOp[] {
  const a = split(before);
  const b = split(after);
  let start = 0;
  while (start < a.length && start < b.length && a[start] === b[start]) start++;
  let endA = a.length;
  let endB = b.length;
  while (endA > start && endB > start && a[endA - 1] === b[endB - 1]) {
    endA--;
    endB--;
  }
  if (start === a.length && start === b.length) return [];
  const ops: LineOp[] = [
    ...a.slice(0, start).map((text): LineOp => ({ kind: "same", text })),
    ...middle(a.slice(start, endA), b.slice(start, endB)),
    ...a.slice(endA).map((text): LineOp => ({ kind: "same", text })),
  ];
  return withContext(ops);
}

/** Keeps CONTEXT lines of each unchanged run next to a change and folds the rest into a gap row. */
function withContext(ops: LineOp[]): LineOp[] {
  const out: LineOp[] = [];
  let i = 0;
  while (i < ops.length) {
    if (ops[i].kind !== "same") {
      out.push(ops[i++]);
      continue;
    }
    let j = i;
    while (j < ops.length && ops[j].kind === "same") j++;
    const run = ops.slice(i, j);
    const head = i === 0 ? 0 : CONTEXT; // lines after a change
    const tail = j === ops.length ? 0 : CONTEXT; // lines before the next change
    if (run.length <= head + tail) out.push(...run);
    else {
      out.push(...run.slice(0, head));
      const hidden = run.length - head - tail;
      // The edges of the text have no change to give context to.
      if (hidden > 0) out.push({ kind: "gap", text: `${hidden} unchanged line${hidden === 1 ? "" : "s"}` });
      out.push(...run.slice(run.length - tail));
    }
    i = j;
  }
  return out;
}
