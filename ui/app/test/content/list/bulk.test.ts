import { describe, expect, it, vi } from "vitest";
import { createFakeBridge, sampleSeed } from "../../support/fakeBridge";
import { runBulk } from "../../../src/content/list/bulk";

async function setup() {
  const b = createFakeBridge(sampleSeed());
  const rows = (await b.listEntries("site1", "posts")).entries;
  return { b, rows };
}
const saves = (b: Awaited<ReturnType<typeof setup>>["b"]) =>
  b.calls
    .filter((c) => c.method === "saveDraft")
    .map((c) => c.args[1] as { ref: { path: string }; fields: Record<string, unknown> });

describe("runBulk", () => {
  it("tag adds the value to each entry's list and reports done", async () => {
    const { b, rows } = await setup();
    const out = await runBulk(
      b,
      "site1",
      rows,
      { kind: "tag", field: "tags", value: "writing" },
      () => {},
    );
    expect(out.map((o) => o.result)).toEqual(["done", "done"]);
    for (const r of rows)
      expect((await b.getEntry("site1", r.ref)).fields.tags).toEqual(["writing"]);
  });

  it("tag keeps existing tags and skips an entry that already has the value", async () => {
    const { b, rows } = await setup();
    const hello = rows.find((r) => r.slug === "hello")!;
    const e = await b.getEntry("site1", hello.ref);
    await b.saveDraft("site1", {
      ref: hello.ref,
      base: e.base,
      fields: { tags: ["a", "writing"] },
    });
    const out = await runBulk(
      b,
      "site1",
      rows,
      { kind: "tag", field: "tags", value: "writing" },
      () => {},
    );
    expect(out.find((o) => o.path === hello.ref.path)).toMatchObject({
      result: "skipped",
      detail: "already had it",
    });
    expect((await b.getEntry("site1", hello.ref)).fields.tags).toEqual(["a", "writing"]);
    const older = rows.find((r) => r.slug === "older")!;
    expect((await b.getEntry("site1", older.ref)).fields.tags).toEqual(["writing"]);
  });

  it("tag skips an entry whose field is not a list", async () => {
    const { b, rows } = await setup();
    const out = await runBulk(
      b,
      "site1",
      rows,
      { kind: "tag", field: "title", value: "x" },
      () => {},
    );
    expect(out.every((o) => o.result === "skipped" && /not a list/.test(o.detail ?? ""))).toBe(
      true,
    );
    expect(saves(b)).toHaveLength(0);
  });

  it("set field writes a number as a number and a boolean as a boolean", async () => {
    const { b, rows } = await setup();
    await runBulk(
      b,
      "site1",
      rows,
      { kind: "set", field: "weight", value: "3", type: "number" },
      () => {},
    );
    await runBulk(
      b,
      "site1",
      rows,
      { kind: "set", field: "featured", value: "true", type: "boolean" },
      () => {},
    );
    const e = await b.getEntry("site1", rows[0].ref);
    expect(e.fields.weight).toBe(3);
    expect(e.fields.featured).toBe(true);
  });

  it("set field rejects text that is not a number, without writing", async () => {
    const { b, rows } = await setup();
    const out = await runBulk(
      b,
      "site1",
      rows,
      { kind: "set", field: "weight", value: "abc", type: "number" },
      () => {},
    );
    expect(out.every((o) => o.result === "failed" && /number/.test(o.detail ?? ""))).toBe(true);
    expect(saves(b)).toHaveLength(0);
  });

  it("move renames into the other collection keeping the slugs", async () => {
    const { b, rows } = await setup();
    const out = await runBulk(b, "site1", rows, { kind: "move", collection: "pages" }, () => {});
    expect(out.map((o) => o.result)).toEqual(["done", "done"]);
    const drafts = await b.listDrafts("site1");
    expect(drafts.map((d) => d.action).sort()).toEqual(["move", "move"]);
    expect(drafts.every((d) => d.collection === "pages")).toBe(true);
  });

  it("move to the collection an entry is already in is skipped", async () => {
    const { b, rows } = await setup();
    const out = await runBulk(b, "site1", rows, { kind: "move", collection: "posts" }, () => {});
    expect(out.every((o) => o.result === "skipped")).toBe(true);
  });

  it("delete makes delete drafts", async () => {
    const { b, rows } = await setup();
    const out = await runBulk(b, "site1", rows, { kind: "delete" }, () => {});
    expect(out.map((o) => o.result)).toEqual(["done", "done"]);
    expect((await b.listDrafts("site1")).map((d) => d.action)).toEqual(["delete", "delete"]);
  });

  it("a failure on one entry is reported and the rest still run", async () => {
    const { b, rows } = await setup();
    b.fail("saveDraft", new Error("the host said no"));
    const out = await runBulk(
      b,
      "site1",
      rows,
      { kind: "tag", field: "tags", value: "x" },
      () => {},
    );
    expect(out.map((o) => o.result)).toEqual(["failed", "done"]);
    expect(out[0].detail).toMatch(/the host said no/);
  });

  it("read-only and pending entries are skipped, not written", async () => {
    const seed = sampleSeed();
    seed.entries!.site1["content/posts/older.md"].readOnly = true;
    const b = createFakeBridge(seed);
    const rows = (await b.listEntries("site1", "posts")).entries;
    const hello = rows.find((r) => r.slug === "hello")!;
    const e = await b.getEntry("site1", hello.ref);
    await b.deleteEntry("site1", hello.ref, e.base);
    const fresh = (await b.listEntries("site1", "posts")).entries;
    b.calls.length = 0;
    const out = await runBulk(
      b,
      "site1",
      fresh,
      { kind: "tag", field: "tags", value: "x" },
      () => {},
    );
    expect(out.map((o) => o.result)).toEqual(["skipped", "skipped"]);
    expect(out.map((o) => o.detail).sort()).toEqual(["read-only", "waiting on a delete or move"]);
    expect(saves(b)).toHaveLength(0);
  });

  it("reports progress 1..N", async () => {
    const { b, rows } = await setup();
    const seen: Array<[number, number]> = [];
    await runBulk(b, "site1", rows, { kind: "delete" }, (d, t) => seen.push([d, t]));
    expect(seen).toEqual([
      [1, 2],
      [2, 2],
    ]);
  });

  it("works one entry at a time, in the order given", async () => {
    const { b, rows } = await setup();
    const spy = vi.spyOn(b, "deleteEntry");
    await runBulk(b, "site1", [...rows].reverse(), { kind: "delete" }, () => {});
    expect(spy.mock.calls.map((c) => c[1].path)).toEqual(
      [...rows].reverse().map((r) => r.ref.path),
    );
  });

  it("tag treats an empty YAML list (null) as no tags yet", async () => {
    const seed = sampleSeed();
    seed.entries!.site1["content/posts/hello.md"].fields.tags = null;
    const b = createFakeBridge(seed);
    const rows = (await b.listEntries("site1", "posts")).entries;
    const out = await runBulk(
      b,
      "site1",
      rows.filter((r) => r.slug === "hello"),
      { kind: "tag", field: "tags", value: "x" },
      () => {},
    );
    expect(out[0].result).toBe("done");
    expect(
      (await b.getEntry("site1", rows.find((r) => r.slug === "hello")!.ref)).fields.tags,
    ).toEqual(["x"]);
  });
});
