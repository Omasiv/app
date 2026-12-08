import { describe, expect, it } from "vitest";
import type { Collection, EntrySummary } from "@omasiv/bridge";
import {
  applyQuery,
  cellText,
  listColumns,
  entryState,
  fieldValues,
  noFilters,
  openingOrder,
  sortableBy,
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

describe("list columns", () => {
  const fields = [
    { name: "title", type: "string" },
    { name: "date", type: "date" },
    { name: "summary", type: "text" },
    { name: "tags", type: "list" },
    { name: "draft", type: "boolean" },
  ] as Collection["fields"];
  const collection = (shown?: string[]): Collection =>
    ({
      name: "posts",
      path: "content/posts",
      filename: "{slug}.md",
      format: "yaml-frontmatter",
      fields,
      ...(shown ? { view: { fields: shown } } : {}),
    }) as Collection;

  it("is the tags field when the collection names none", () => {
    expect(listColumns(collection())).toEqual(["tags"]);
  });

  it("leaves out a ticked title, which the row's own title column already shows", () => {
    expect(listColumns(collection(["title", "summary"]))).toEqual(["summary"]);
  });

  it("is exactly the ticked fields, in the order ticked", () => {
    expect(listColumns(collection(["date", "summary", "tags"]))).toEqual([
      "date",
      "summary",
      "tags",
    ]);
  });

  it("turns each value into row text: a list comma-separated, true as yes, false as nothing", () => {
    expect(cellText(["Local-first", "Pro"])).toBe("Local-first, Pro");
    expect(cellText(true)).toBe("yes");
    expect(cellText(false)).toBe("");
    expect(cellText(undefined)).toBe("");
  });
});

describe("list view", () => {
  const base = {
    name: "posts",
    path: "content/posts",
    filename: "{slug}.md",
    format: "yaml-frontmatter",
    fields: [],
  } as unknown as Collection;

  it("opens in the view's default order, newest first when it says desc", () => {
    expect(openingOrder(base)).toEqual({ sort: "title", desc: false });
    const c = { ...base, view: { default: { sort: "publishedAt", order: "desc" } } } as Collection;
    expect(openingOrder(c)).toEqual({ sort: "publishedAt", desc: true });
  });

  it("sorts by any column unless the view names the ones a reader may use", () => {
    expect(sortableBy(base, "state")).toBe(true);
    const c = { ...base, view: { sort: ["publishedAt", "title"] } } as Collection;
    expect(sortableBy(c, "publishedAt")).toBe(true);
    expect(sortableBy(c, "state")).toBe(false);
  });

  it("search matches the view's search fields as well as the title", () => {
    const e = row("a", {
      title: "Hello",
      fields: { summary: "About pasta" },
    } as Partial<EntrySummary>);
    expect(applyQuery([e], { ...noFilters, text: "pasta" }, "title")).toEqual([]);
    expect(applyQuery([e], { ...noFilters, text: "pasta" }, "title", false, ["summary"])).toEqual([
      e,
    ]);
  });
});
