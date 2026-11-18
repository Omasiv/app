import { describe, expect, it } from "vitest";
import { conflictOf, errorText, isNoLibrary } from "@pressroom/bridge";
import { createFakeBridge, sampleSeed } from "./fakeBridge";

const ref = { collection: "posts", path: "content/posts/hello.md" };

describe("fakeBridge", () => {
  it("saves to a draft and reports no-op saves", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    expect(e.source).toBe("main");
    const r = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    expect(r.changed).toBe(true);
    const again = await b.getEntry("site1", ref);
    expect(again.source).toBe("draft");
    expect(again.fields.title).toBe("New");
    expect(again.base).not.toBe(e.base);
    const same = await b.saveDraft("site1", { ref, base: again.base, fields: { title: "New" } });
    expect(same.changed).toBe(false);
    const drafts = await b.listDrafts("site1");
    expect(drafts.map((d) => d.draft.entry.path)).toContain(ref.path);
    const list = await b.listEntries("site1", "posts");
    expect(list.entries.find((x) => x.ref.path === ref.path)?.hasDraft).toBe(true);
  });

  it("refuses a stale base like the core", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref, base: e.base, fields: { title: "One" } });
    await expect(b.saveDraft("site1", { ref, base: e.base, fields: { title: "Two" } })).rejects.toThrow(/changed elsewhere/);
  });

  it("fails on demand and records calls", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("saveDraft", new Error("changed elsewhere since it was opened; reload it"));
    await expect(b.saveDraft("site1", { ref, base: "x", fields: {} })).rejects.toThrow(/changed elsewhere/);
    expect(b.calls.at(-1)).toEqual({ method: "saveDraft", args: ["site1", { ref, base: "x", fields: {} }] });
    const e = await b.getEntry("site1", ref);
    await expect(b.saveDraft("site1", { ref, base: e.base, fields: { title: "ok" } })).resolves.toMatchObject({ changed: true });
  });

  it("creates new entries and refuses duplicates", async () => {
    const b = createFakeBridge(sampleSeed());
    const r = await b.saveDraft("site1", { ref: { collection: "posts", path: "" }, base: "", new: true, slug: "fresh", fields: { title: "Fresh" } });
    expect(r.draft.entry.path).toBe("content/posts/fresh.md");
    await expect(b.saveDraft("site1", { ref: { collection: "posts", path: "" }, base: "", new: true, slug: "fresh", fields: {} })).rejects.toThrow(/already exists/);
    const list = await b.listEntries("site1", "posts");
    expect(list.entries.find((x) => x.ref.path === r.draft.entry.path)).toMatchObject({ draftOnly: true, hasDraft: true });
  });

  it("drives sign-in by hand", async () => {
    const b = createFakeBridge(sampleSeed());
    const s = await b.startSignIn({ host: "github.com" });
    const wait = b.waitSignIn(s.id);
    b.resolveSignIn(s.id);
    await expect(wait).resolves.toMatchObject({ auth: "github-app" });
    const s2 = await b.startSignIn({ host: "github.com" });
    const wait2 = b.waitSignIn(s2.id);
    b.expireSignIn(s2.id);
    await expect(wait2).rejects.toThrow(/expired/);
  });

  it("publishes, discards and refuses stale drafts like the core", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "One" } });
    const later = await b.saveDraft("site1", { ref, base: draft.rev, fields: { title: "Two" } });
    const stale = await b.publish("site1", draft).catch((x) => x);
    expect(conflictOf(stale)).toEqual({ kind: "stale", path: ref.path });
    await expect(b.discardDraft("site1", draft)).rejects.toThrow(/changed since/);
    await b.publish("site1", later.draft);
    expect(await b.listDrafts("site1")).toEqual([]);
    expect((await b.getEntry("site1", ref)).fields.title).toBe("Two");
    const d2 = await b.saveDraft("site1", { ref, base: (await b.getEntry("site1", ref)).base, fields: { title: "Three" } });
    await b.discardDraft("site1", d2.draft);
    expect((await b.getEntry("site1", ref)).source).toBe("main");
  });

  it("reports a path conflict and restarts the draft", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Mine" } });
    b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
    const err = await b.publish("site1", draft).catch((x) => x);
    expect(conflictOf(err)).toEqual({ kind: "path", path: ref.path });
    expect(errorText(err)).toBe(`${ref.path} changed on the publish branch`);
    const pub = await b.getPublished("site1", ref);
    expect(pub.fields.title).toBe("Theirs");
    b.editMainElsewhere("site1", ref.path, { title: "Theirs again" });
    expect(conflictOf(await b.restartDraft("site1", draft, pub.base).catch((x) => x))?.kind).toBe("path");
    const restarted = await b.restartDraft("site1", draft, (await b.getPublished("site1", ref)).base);
    await b.publish("site1", restarted);
    expect((await b.getEntry("site1", ref)).fields.title).toBe("Mine");
  });

  it("saves directly only without a draft", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const r = await b.saveDirect("site1", { ref, base: e.base, fields: { title: "Direct" } });
    expect(r.changed).toBe(true);
    expect(await b.listDrafts("site1")).toEqual([]);
    await b.saveDraft("site1", { ref, base: r.mainRev, fields: { title: "D" } });
    const err = await b.saveDirect("site1", { ref, base: r.mainRev, fields: { title: "X" } }).catch((x) => x);
    expect(conflictOf(err)?.kind).toBe("has-draft");
  });

  it("a published entry's base is the branch's revision, and other files moving is no conflict", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    b.editMainElsewhere("site1", "content/posts/older.md", { title: "Other" });
    const now = await b.getEntry("site1", ref);
    expect(now.base).not.toBe(e.base);
    await expect(b.saveDirect("site1", { ref, base: e.base, fields: { title: "Fine" } })).resolves.toMatchObject({ changed: true });
  });

  it("adds images to the entry's draft like the core", async () => {
    const b = createFakeBridge(sampleSeed());
    const jpeg = btoa("\xFF\xD8\xFF\xE0rest");
    const e = await b.getEntry("site1", ref);
    const r = await b.addMedia("site1", { entry: ref, base: e.base, name: "My Photo.JPG", data: jpeg });
    expect(r).toMatchObject({ url: "/images/my-photo.jpg", path: "static/images/my-photo.jpg" });
    const d = await b.getEntry("site1", ref);
    expect(d.source).toBe("draft");
    expect(d.base).toBe(r.draft!.rev);
    expect((await b.getMedia("site1", ref, r.url)).mime).toBe("image/jpeg");
    await expect(b.addMedia("site1", { entry: ref, base: e.base, name: "x.jpg", data: jpeg })).rejects.toThrow(/changed elsewhere/);
    await expect(b.addMedia("site1", { entry: ref, base: d.base, name: "x.txt", data: btoa("hello") })).rejects.toThrow(/not a supported image/);
    await b.discardDraft("site1", r.draft!);
    expect(b.images("site1")).toEqual({});
  });
});

describe("fakeBridge library", () => {
  it("has no library until one is set, then saves links once per URL", async () => {
    const b = createFakeBridge(sampleSeed());
    expect((await b.getLibrary()).set).toBe(false);
    const err = await b.listSaved().catch((e: unknown) => e);
    expect(isNoLibrary(err)).toBe(true);
    await b.setLibrary("https://github.com/me/library.git", "main");
    const first = await b.saveItem({ url: "https://example.com/a", note: "why", highlights: ["one"] });
    expect(first.copy).toBe("fetched");
    expect(first.highlightList.map((h) => h.text)).toEqual(["one"]);
    const again = await b.saveItem({ url: "https://example.com/a", highlights: ["two"] });
    expect(again.id).toBe(first.id);
    expect(again.highlights).toBe(2);
    expect(await b.listSaved()).toHaveLength(1);
    const pasted = await b.updateSaved(first.id, { copyText: "" });
    expect(pasted.copy).toBe("none");
    await b.deleteSaved(first.id);
    expect(await b.listSaved()).toHaveLength(0);
  });

  it("keeps both links for a Hacker News item", async () => {
    const b = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "https://github.com/me/library.git", branch: "main" } });
    const it = await b.saveItem({ url: "https://news.ycombinator.com/item?id=42" });
    expect(it.discussion).toBe("https://news.ycombinator.com/item?id=42");
    expect(it.url).not.toBe(it.discussion);
  });

  it("reports a draft's files and whether it is behind", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    expect(await b.getDraftChanges("site1", draft)).toEqual({ behind: false, files: [{ path: ref.path, kind: "changed", size: expect.any(Number), lfs: false }] });
    b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
    expect((await b.getDraftChanges("site1", draft)).behind).toBe(true);
  });

  it("list rows carry fields, words and the draft's edit time", async () => {
    const b = createFakeBridge(sampleSeed());
    const before = (await b.listEntries("site1", "posts")).entries.find((e) => e.ref.path === ref.path)!;
    expect(before.fields).toMatchObject({ title: "Hello" });
    expect(before.fields).not.toHaveProperty("body");
    expect(before.words).toBe(2);
    expect(before.editedAt).toBeUndefined();
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    const after = (await b.listEntries("site1", "posts")).entries.find((x) => x.ref.path === ref.path)!;
    expect(after.fields.title).toBe("New");
    expect(after.editedAt).toBeTruthy();
  });
});
