/** Deep equality for JSON values; object key order does not matter. */
export function sameValue(a: unknown, b: unknown): boolean {
  if (a === b) return true;
  if (Array.isArray(a) || Array.isArray(b)) {
    return (
      Array.isArray(a) &&
      Array.isArray(b) &&
      a.length === b.length &&
      a.every((x, i) => sameValue(x, b[i]))
    );
  }
  if (a && b && typeof a === "object" && typeof b === "object") {
    const ka = Object.keys(a).filter((k) => (a as Record<string, unknown>)[k] !== undefined);
    const kb = Object.keys(b).filter((k) => (b as Record<string, unknown>)[k] !== undefined);
    return (
      ka.length === kb.length &&
      ka.every((k) =>
        sameValue((a as Record<string, unknown>)[k], (b as Record<string, unknown>)[k]),
      )
    );
  }
  return false;
}

/**
 * What a save must send: the keys whose value changed (whole values, so a
 * nested change sends the whole object), and keys that were there and are
 * now cleared.
 */
export function formDiff(
  original: Record<string, unknown>,
  current: Record<string, unknown>,
): { fields: Record<string, unknown>; delete: string[] } {
  const fields: Record<string, unknown> = {};
  const del: string[] = [];
  for (const [k, v] of Object.entries(current)) {
    if (v === undefined) {
      if (original[k] !== undefined) del.push(k);
    } else if (!sameValue(original[k], v)) {
      fields[k] = v;
    }
  }
  for (const k of Object.keys(original)) {
    if (original[k] !== undefined && !(k in current)) del.push(k);
  }
  return { fields, delete: del };
}
