export type DiffLine = { kind: "same" | "add" | "del"; text: string };

/**
 * A line diff from `before` to `after`: the longest common run of lines is kept, the rest is
 * marked deleted (only in before) or added (only in after). Bodies are small, so the plain
 * O(n·m) table is fine; very long ones fall back to "everything changed".
 */
export function lineDiff(before: string, after: string): DiffLine[] {
  const a = before.split("\n");
  const b = after.split("\n");
  if (a.length * b.length > 4_000_000)
    return [
      ...a.map((text): DiffLine => ({ kind: "del", text })),
      ...b.map((text): DiffLine => ({ kind: "add", text })),
    ];
  const n = a.length;
  const m = b.length;
  // lcs[i][j]: the common length of a[i..] and b[j..].
  const lcs = Array.from({ length: n + 1 }, () => new Uint32Array(m + 1));
  for (let i = n - 1; i >= 0; i--)
    for (let j = m - 1; j >= 0; j--)
      lcs[i][j] = a[i] === b[j] ? lcs[i + 1][j + 1] + 1 : Math.max(lcs[i + 1][j], lcs[i][j + 1]);
  const out: DiffLine[] = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      out.push({ kind: "same", text: a[i] });
      i++;
      j++;
    } else if (lcs[i + 1][j] >= lcs[i][j + 1]) out.push({ kind: "del", text: a[i++] });
    else out.push({ kind: "add", text: b[j++] });
  }
  while (i < n) out.push({ kind: "del", text: a[i++] });
  while (j < m) out.push({ kind: "add", text: b[j++] });
  return out;
}

export type Hunk = { kind: "lines"; lines: DiffLine[] } | { kind: "gap"; count: number };

/** Groups a diff for display: changes with `context` unchanged lines around them, the rest folded. */
export function hunks(diff: DiffLine[], context = 2): Hunk[] {
  const keep = new Array<boolean>(diff.length).fill(false);
  diff.forEach((d, i) => {
    if (d.kind === "same") return;
    for (let k = Math.max(0, i - context); k <= Math.min(diff.length - 1, i + context); k++)
      keep[k] = true;
  });
  const out: Hunk[] = [];
  let gap = 0;
  diff.forEach((d, i) => {
    if (keep[i]) {
      if (gap) out.push({ kind: "gap", count: gap });
      gap = 0;
      const last = out[out.length - 1];
      if (last?.kind === "lines") last.lines.push(d);
      else out.push({ kind: "lines", lines: [d] });
    } else gap++;
  });
  if (gap) out.push({ kind: "gap", count: gap });
  return out;
}
