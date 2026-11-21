import { describe, expect, it } from "vitest";
import type { EntrySummary } from "@pressroom/bridge";
import {
  applyQuery,
  entryState,
  fieldValues,
  noFilters,
  type Filters,
} from "../../../src/content/list";

const row = (slug: string, over: Partial<EntrySummary> = {}): EntrySummary => ({
  ref: { collection: "posts", path: `content/posts/${slug}.md` },
  slug,
  title: slug.toUpperCase(),
  date: "",
  hasDraft: false,
  draftOnly: false,
  fields: {},
  words: 0,
  ...over,
});
const f = (over: Partial<Filters>): Filters => ({ ...noFilters, ...over });
const slugs = (rs: EntrySummary[]) => rs.map((r) => r.slug);

describe("applyQuery", () => {
  const rows = [
    row("alpha", {
      title: "Plain text",
      date: "2026-03-01",
      fields: { tags: ["writing", "tools"], series: "Tools I use" },
    }),
    row("beta", {
      title: "Why git",
      date: "2026-01-10",
      hasDraft: true,
      fields: { tags: ["git"], draft: true },
    }),
    row("gamma", {
      title: "Zeta notes",
      date: "",
      draftOnly: true,
      hasDraft: true,
      fields: { tags: [1, 2] },
    }),
    row("delta", { title: "Archive", date: "2025-12-24" }),
  ];

  it("entryState reads the draft flags", () => {
    expect(rows.map(entryState)).toEqual(["published", "draft", "new", "published"]);
  });

  it("text matches title and slug, ignoring case", () => {
    expect(slugs(applyQuery(rows, f({ text: "PLAIN" }), "date"))).toEqual(["alpha"]);
    expect(slugs(applyQuery(rows, f({ text: "gam" }), "date"))).toEqual(["gamma"]);
  });

  it("states are any-of", () => {
    expect(slugs(applyQuery(rows, f({ states: ["draft", "new"] }), "date")).sort()).toEqual([
      "beta",
      "gamma",
    ]);
  });

  it("a field filter matches inside a list, ignoring case", () => {
    expect(
      slugs(applyQuery(rows, f({ fields: [{ name: "tags", value: "Writing" }] }), "date")),
    ).toEqual(["alpha"]);
  });

  it("a scalar field filter must equal the value", () => {
    expect(
      slugs(applyQuery(rows, f({ fields: [{ name: "series", value: "tools i use" }] }), "date")),
    ).toEqual(["alpha"]);
    expect(applyQuery(rows, f({ fields: [{ name: "series", value: "Tools" }] }), "date")).toEqual(
      [],
    );
  });

  it("several field filters must all match", () => {
    expect(
      slugs(
        applyQuery(
          rows,
          f({
            fields: [
              { name: "tags", value: "git" },
              { name: "draft", value: "true" },
            ],
          }),
          "date",
        ),
      ),
    ).toEqual(["beta"]);
  });

  it("numbers in a list field are compared as text and do not throw", () => {
    expect(slugs(applyQuery(rows, f({ fields: [{ name: "tags", value: "2" }] }), "date"))).toEqual([
      "gamma",
    ]);
  });

  it("a date range excludes entries with no date", () => {
    expect(slugs(applyQuery(rows, f({ from: "2026-01-01" }), "date"))).toEqual(["alpha", "beta"]);
    expect(slugs(applyQuery(rows, f({ to: "2026-01-10" }), "date"))).toEqual(["beta", "delta"]);
  });

  it("date sort is newest first with missing dates last", () => {
    expect(slugs(applyQuery(rows, noFilters, "date"))).toEqual(["alpha", "beta", "delta", "gamma"]);
  });

  it("title sort is A to Z", () => {
    expect(slugs(applyQuery(rows, noFilters, "title"))).toEqual([
      "delta",
      "alpha",
      "beta",
      "gamma",
    ]);
  });

  it("state sort puts new, then drafts, then published", () => {
    expect(slugs(applyQuery(rows, noFilters, "state"))).toEqual([
      "gamma",
      "beta",
      "alpha",
      "delta",
    ]);
  });

  it("does not change the rows it is given", () => {
    const copy = [...rows];
    applyQuery(rows, noFilters, "title");
    expect(rows).toEqual(copy);
  });

  it("5,000 rows filter in under 100 ms", () => {
    const many = Array.from({ length: 5000 }, (_, i) =>
      row(`p${i}`, {
        title: `Post ${i}`,
        date: `2026-01-${String((i % 28) + 1).padStart(2, "0")}`,
        fields: { tags: ["a", `t${i % 50}`] },
      }),
    );
    const t = performance.now();
    const out = applyQuery(
      many,
      f({ text: "post 4", fields: [{ name: "tags", value: "t7" }] }),
      "title",
    );
    expect(performance.now() - t).toBeLessThan(100);
    expect(out.length).toBeGreaterThan(0);
  });
});

describe("fieldValues", () => {
  it("lists distinct values, most used first, from scalars and lists", () => {
    const rows = [
      row("a", { fields: { tags: ["x", "y"] } }),
      row("b", { fields: { tags: ["y"] } }),
      row("c", { fields: { tags: ["y", "z"] } }),
      row("d", {}),
    ];
    expect(fieldValues(rows, "tags")).toEqual(["y", "x", "z"]);
    expect(fieldValues(rows, "missing")).toEqual([]);
  });
});
