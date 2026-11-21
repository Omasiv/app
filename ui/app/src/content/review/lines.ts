export type LineOp = { kind: "same" | "add" | "del"; text: string } | { kind: "gap"; text: string };

const CONTEXT = 2;

const split = (s: string): string[] => {
  const t = s.replace(/\r\n/g, "\n").replace(/\n$/, "");
  return t === "" ? [] : t.split("\n");
};

/** Edit distances above this are shown as the middle replaced: a diff that large cannot be read anyway. */
const MAX_EDITS = 1500;

/**
 * Edit script for the lines left after the shared start and end are cut off:
 * Myers' O(ND) greedy algorithm, so a few edits in a long text cost little.
 */
function middle(a: string[], b: string[]): LineOp[] {
  const replaced = (): LineOp[] => [
    ...a.map((text): LineOp => ({ kind: "del", text })),
    ...b.map((text): LineOp => ({ kind: "add", text })),
  ];
  const n = a.length;
  const m = b.length;
  const max = Math.min(n + m, MAX_EDITS);
  const off = max + 1;
  const v = new Int32Array(2 * max + 3);
  const trace: Int32Array[] = [];
  let found = -1;
  for (let d = 0; d <= max && found < 0; d++) {
    trace.push(v.slice());
    for (let k = -d; k <= d; k += 2) {
      let x =
        k === -d || (k !== d && v[off + k - 1] < v[off + k + 1])
          ? v[off + k + 1]
          : v[off + k - 1] + 1;
      let y = x - k;
      while (x < n && y < m && a[x] === b[y]) {
        x++;
        y++;
      }
      v[off + k] = x;
      if (x >= n && y >= m) {
        found = d;
        break;
      }
    }
  }
  if (found < 0) return replaced();
  // Walk the trace back from the end to the start.
  const out: LineOp[] = [];
  let x = n;
  let y = m;
  for (let d = found; d > 0; d--) {
    const t = trace[d];
    const k = x - y;
    const down = k === -d || (k !== d && t[off + k - 1] < t[off + k + 1]);
    const pk = down ? k + 1 : k - 1;
    const px = t[off + pk];
    const py = px - pk;
    while (
      x > px &&
      y > py &&
      x - 1 >= (down ? px : px + 1) &&
      y - 1 >= (down ? py + 1 : py) &&
      a[x - 1] === b[y - 1]
    ) {
      out.push({ kind: "same", text: a[x - 1] });
      x--;
      y--;
    }
    if (down) out.push({ kind: "add", text: b[y - 1] });
    else out.push({ kind: "del", text: a[x - 1] });
    x = px;
    y = py;
  }
  while (x > 0 && y > 0) {
    out.push({ kind: "same", text: a[x - 1] });
    x--;
    y--;
  }
  return out.reverse();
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
      if (hidden > 0)
        out.push({ kind: "gap", text: `${hidden} unchanged line${hidden === 1 ? "" : "s"}` });
      out.push(...run.slice(run.length - tail));
    }
    i = j;
  }
  return out;
}
