import { describe, expect, it } from "vitest";
import { formDiff } from "../../src/form/diff";

describe("formDiff", () => {
  const o = { title: "Hi", tags: ["a", "b"], meta: { a: 1, b: { c: 2 } }, n: 3 };
  const cases: {
    name: string;
    current: Record<string, unknown>;
    want: ReturnType<typeof formDiff>;
  }[] = [
    { name: "unchanged", current: structuredClone(o), want: { fields: {}, delete: [] } },
    {
      name: "one string",
      current: { ...structuredClone(o), title: "Ho" },
      want: { fields: { title: "Ho" }, delete: [] },
    },
    {
      name: "nested object sends the whole object",
      current: { ...structuredClone(o), meta: { a: 1, b: { c: 3 } } },
      want: { fields: { meta: { a: 1, b: { c: 3 } } }, delete: [] },
    },
    {
      name: "list reorder is a change",
      current: { ...structuredClone(o), tags: ["b", "a"] },
      want: { fields: { tags: ["b", "a"] }, delete: [] },
    },
    {
      name: "cleared key is deleted",
      current: { ...structuredClone(o), n: undefined },
      want: { fields: {}, delete: ["n"] },
    },
    {
      name: "new key is set",
      current: { ...structuredClone(o), extra: true },
      want: { fields: { extra: true }, delete: [] },
    },
    {
      name: "new key left empty is nothing",
      current: { ...structuredClone(o), extra: undefined },
      want: { fields: {}, delete: [] },
    },
    {
      name: "key order inside objects does not matter",
      current: { ...structuredClone(o), meta: { b: { c: 2 }, a: 1 } },
      want: { fields: {}, delete: [] },
    },
  ];
  for (const c of cases) it(c.name, () => expect(formDiff(o, c.current)).toEqual(c.want));
});
