import { sameValue } from "@pressroom/forms";

export interface FieldDiff {
  key: string;
  before: string;
  after: string;
}

const show = (v: unknown): string => {
  if (v === undefined || v === null || v === "") return "—";
  if (Array.isArray(v))
    return v
      .map((x) => (typeof x === "object" && x !== null ? JSON.stringify(x) : String(x)))
      .join(", ");
  if (typeof v === "object") return JSON.stringify(v);
  return String(v);
};

/** The fields that differ, as text: in `keys` order, then any other keys, before's first. */
export function diffFields(
  before: Record<string, unknown>,
  after: Record<string, unknown>,
  keys: string[],
): FieldDiff[] {
  const all = [...new Set([...keys, ...Object.keys(before), ...Object.keys(after)])];
  return all
    .filter((k) => !sameValue(before[k], after[k]))
    .map((key) => ({ key, before: show(before[key]), after: show(after[key]) }));
}
