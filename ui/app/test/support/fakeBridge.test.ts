import { describe, expect, it } from "vitest";
import { conflictOf, errorText, isMapInvalid, isMapStale, isNoLibrary } from "@pressroom/bridge";
import type { Link, LinkReport, MapEdge, MapNode, MapScope } from "@pressroom/bridge";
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
    await expect(
      b.saveDraft("site1", { ref, base: e.base, fields: { title: "Two" } }),
    ).rejects.toThrow(/changed elsewhere/);
  });

  it("fails on demand and records calls", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("saveDraft", new Error("changed elsewhere since it was opened; reload it"));
    await expect(b.saveDraft("site1", { ref, base: "x", fields: {} })).rejects.toThrow(
      /changed elsewhere/,
    );
    expect(b.calls.at(-1)).toEqual({
      method: "saveDraft",
      args: ["site1", { ref, base: "x", fields: {} }],
    });
    const e = await b.getEntry("site1", ref);
    await expect(
      b.saveDraft("site1", { ref, base: e.base, fields: { title: "ok" } }),
    ).resolves.toMatchObject({ changed: true });
  });

  it("creates new entries and refuses duplicates", async () => {
    const b = createFakeBridge(sampleSeed());
    const r = await b.saveDraft("site1", {
      ref: { collection: "posts", path: "" },
      base: "",
      new: true,
      slug: "fresh",
      fields: { title: "Fresh" },
    });
    expect(r.draft.entry.path).toBe("content/posts/fresh.md");
    await expect(
      b.saveDraft("site1", {
        ref: { collection: "posts", path: "" },
        base: "",
        new: true,
        slug: "fresh",
        fields: {},
      }),
    ).rejects.toThrow(/already exists/);
    const list = await b.listEntries("site1", "posts");
    expect(list.entries.find((x) => x.ref.path === r.draft.entry.path)).toMatchObject({
      draftOnly: true,
      hasDraft: true,
    });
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
    const d2 = await b.saveDraft("site1", {
      ref,
      base: (await b.getEntry("site1", ref)).base,
      fields: { title: "Three" },
    });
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
    expect(conflictOf(await b.restartDraft("site1", draft, pub.base).catch((x) => x))?.kind).toBe(
      "path",
    );
    const restarted = await b.restartDraft(
      "site1",
      draft,
      (await b.getPublished("site1", ref)).base,
    );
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
    const err = await b
      .saveDirect("site1", { ref, base: r.mainRev, fields: { title: "X" } })
      .catch((x) => x);
    expect(conflictOf(err)?.kind).toBe("has-draft");
  });

  it("a published entry's base is the branch's revision, and other files moving is no conflict", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    b.editMainElsewhere("site1", "content/posts/older.md", { title: "Other" });
    const now = await b.getEntry("site1", ref);
    expect(now.base).not.toBe(e.base);
    await expect(
      b.saveDirect("site1", { ref, base: e.base, fields: { title: "Fine" } }),
    ).resolves.toMatchObject({ changed: true });
  });

  it("adds images to the entry's draft like the core", async () => {
    const b = createFakeBridge(sampleSeed());
    const jpeg = btoa("\xFF\xD8\xFF\xE0rest");
    const e = await b.getEntry("site1", ref);
    const r = await b.addMedia("site1", {
      entry: ref,
      base: e.base,
      name: "My Photo.JPG",
      data: jpeg,
    });
    expect(r).toMatchObject({ url: "/images/my-photo.jpg", path: "static/images/my-photo.jpg" });
    const d = await b.getEntry("site1", ref);
    expect(d.source).toBe("draft");
    expect(d.base).toBe(r.draft!.rev);
    expect((await b.getMedia("site1", ref, r.url)).mime).toBe("image/jpeg");
    await expect(
      b.addMedia("site1", { entry: ref, base: e.base, name: "x.jpg", data: jpeg }),
    ).rejects.toThrow(/changed elsewhere/);
    await expect(
      b.addMedia("site1", { entry: ref, base: d.base, name: "x.txt", data: btoa("hello") }),
    ).rejects.toThrow(/not a supported image/);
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
    const first = await b.saveItem({
      url: "https://example.com/a",
      note: "why",
      highlights: ["one"],
    });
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
    const b = createFakeBridge({
      ...sampleSeed(),
      library: { repoUrl: "https://github.com/me/library.git", branch: "main" },
    });
    const it = await b.saveItem({ url: "https://news.ycombinator.com/item?id=42" });
    expect(it.discussion).toBe("https://news.ycombinator.com/item?id=42");
    expect(it.url).not.toBe(it.discussion);
  });

  it("reports a draft's files and whether it is behind", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    expect(await b.getDraftChanges("site1", draft)).toEqual({
      behind: false,
      message: `Publish ${ref.path}`,
      files: [{ path: ref.path, kind: "changed", size: expect.any(Number), lfs: false }],
    });
    b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
    expect((await b.getDraftChanges("site1", draft)).behind).toBe(true);
  });

  it("publishes with the given message, else the suggested one", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    await b.publish("site1", draft, { message: " Fix title " });
    expect((await b.entryHistory("site1", ref)).commits[0].message).toBe("Fix title");
  });

  it("list rows carry fields, words and the draft's edit time", async () => {
    const b = createFakeBridge(sampleSeed());
    const before = (await b.listEntries("site1", "posts")).entries.find(
      (e) => e.ref.path === ref.path,
    )!;
    expect(before.fields).toMatchObject({ title: "Hello" });
    expect(before.fields).not.toHaveProperty("body");
    expect(before.words).toBe(2);
    expect(before.editedAt).toBeUndefined();
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    const after = (await b.listEntries("site1", "posts")).entries.find(
      (x) => x.ref.path === ref.path,
    )!;
    expect(after.fields.title).toBe("New");
    expect(after.editedAt).toBeTruthy();
  });
});

describe("fakeBridge links", () => {
  const link = (over: Partial<Link> = {}): Link => ({
    ref,
    title: "Hello",
    line: 12,
    bodyLine: 9,
    col: 4,
    text: "x",
    url: "/posts/gone/",
    kind: "internal",
    status: "broken",
    detail: "Entry not found",
    ...over,
  });
  const report = (links: Link[]): LinkReport => ({
    links,
    total: links.length + 3,
    unchecked: [],
    uncheckedExternal: 2,
    checkedAt: "2026-11-19T00:00:00Z",
    rev: "r1",
    truncated: false,
  });

  it("returns the set report and defaults to none", async () => {
    const b = createFakeBridge(sampleSeed());
    expect(await b.checkLinks("site1")).toMatchObject({
      links: [],
      total: 0,
      unchecked: [],
      uncheckedExternal: 0,
    });
    b.setLinks(report([link()]));
    expect((await b.checkLinks("site1")).links).toHaveLength(1);
  });

  it("runs an external check until finished, or cancelled", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setLinks(report([]));
    expect(await b.externalCheckStatus("site1")).toMatchObject({ running: false });
    await b.startExternalCheck("site1");
    expect(await b.externalCheckStatus("site1")).toMatchObject({
      running: true,
      done: 0,
      total: 2,
    });
    b.setExternalProgress("site1", 1, 2);
    expect(await b.externalCheckStatus("site1")).toMatchObject({
      running: true,
      done: 1,
      total: 2,
    });
    b.finishExternalCheck(report([link({ kind: "external", url: "https://x.test/" })]));
    expect(await b.externalCheckStatus("site1")).toMatchObject({
      running: false,
      cancelled: false,
    });
    expect((await b.checkLinks("site1")).links[0].url).toBe("https://x.test/");
    await b.startExternalCheck("site1");
    await b.cancelExternalCheck("site1");
    expect(await b.externalCheckStatus("site1")).toMatchObject({ running: false, cancelled: true });
  });

  it("ignores every link with a URL", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setLinks(report([link(), link({ bodyLine: 20 }), link({ url: "/other/" })]));
    await b.ignoreLink("site1", "/posts/gone/", true);
    expect((await b.checkLinks("site1")).links.map((l) => !!l.ignored)).toEqual([
      true,
      true,
      false,
    ]);
    await b.ignoreLink("site1", "/posts/gone/", false);
    expect((await b.checkLinks("site1")).links.some((l) => l.ignored)).toBe(false);
  });

  it("fixes a link: removes it from the report, or refuses when it is not there", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setLinks(report([link(), link({ bodyLine: 20 })]));
    const r = await b.fixLink("site1", {
      ref,
      bodyLine: 9,
      col: 4,
      old: "/posts/gone/",
      new: "/posts/here/",
    });
    expect(r.changed).toBe(true);
    expect((await b.checkLinks("site1")).links.map((l) => l.bodyLine)).toEqual([20]);
    await expect(
      b.fixLink("site1", { ref, bodyLine: 9, col: 4, old: "/posts/gone/", new: "/x/" }),
    ).rejects.toThrow();
    try {
      await b.fixLink("site1", { ref, bodyLine: 9, col: 4, old: "/posts/gone/", new: "/x/" });
    } catch (e) {
      expect(conflictOf(e)?.kind).toBe("stale");
    }
  });

  it("rechecks, finds a Wayback copy, lists headings", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setLinks(
      report([link({ kind: "external", url: "https://x.test/", status: "broken", detail: "404" })]),
    );
    expect((await b.recheckLink("site1", "https://x.test/")).url).toBe("https://x.test/");
    expect(await b.waybackCopy("https://x.test/")).toBe(
      "https://web.archive.org/web/2020/https://x.test/",
    );
    expect(await b.entryHeadings("site1", ref)).toEqual([]);
    b.setHeadings(ref, ["intro", "setup"]);
    expect(await b.entryHeadings("site1", ref)).toEqual(["intro", "setup"]);
  });
});

describe("fakeBridge entryLinks", () => {
  it("returns what was set for the entry, else nothing", async () => {
    const b = createFakeBridge(sampleSeed());
    expect(await b.entryLinks("site1", ref)).toEqual({ outgoing: [], incoming: [] });
    const l = {
      ref,
      title: "Hello",
      line: 5,
      bodyLine: 1,
      col: 0,
      text: "t",
      url: "/x/",
      kind: "internal" as const,
      status: "ok" as const,
      detail: "",
    };
    b.setEntryLinks(ref, { outgoing: [l], incoming: [] });
    expect((await b.entryLinks("site1", ref)).outgoing).toEqual([l]);
  });
});

describe("fakeBridge relation and data options", () => {
  it("offers the published entries of a collection, by title", async () => {
    const b = createFakeBridge(sampleSeed());
    const opts = await b.relationOptions("site1", "posts");
    expect(opts.length).toBeGreaterThan(0);
    expect(opts.map((o) => o.label)).toEqual(
      [...opts.map((o) => o.label)].sort((a, c) => a.toLowerCase().localeCompare(c.toLowerCase())),
    );
    expect(opts.find((o) => o.value === ref.path)?.label).toBe("Hello");
    await expect(b.relationOptions("site1", "nope")).rejects.toThrow(/not found/);
  });
  it("returns the records set for a data file", async () => {
    const b = createFakeBridge(sampleSeed());
    expect(await b.dataRefOptions("site1", "data/authors.yml")).toEqual([]);
    b.setDataRefOptions("data/authors.yml", [{ value: "sid", label: "Sid" }]);
    expect(await b.dataRefOptions("site1", "data/authors.yml", "people")).toEqual([
      { value: "sid", label: "Sid" },
    ]);
  });
});

describe("fakeBridge preview", () => {
  it("is stopped until started, then follows the outcome set for the site", async () => {
    const b = createFakeBridge(sampleSeed());
    expect((await b.previewStatus("site1")).state).toBe("stopped");
    await expect(b.updatePreview("site1", { ref, fields: {}, base: "x" })).rejects.toThrow(
      /not started/,
    );
    await expect(b.previewPage("site1", ref)).rejects.toThrow(/not running/);
    await b.startPreview("site1");
    const st = await b.previewStatus("site1");
    expect(st).toMatchObject({ state: "ready", url: "http://127.0.0.1:4321" });
    await b.updatePreview("site1", { ref, fields: {}, base: "x" });
    expect((await b.previewPage("site1", ref)).url).toMatch(/^http:\/\/127\.0\.0\.1:4321\/.+\/$/);
    await b.stopPreview("site1");
    expect((await b.previewStatus("site1")).state).toBe("stopped");
  });
  it("can lead to missing dependencies, which are checked again on the next start", async () => {
    const b = createFakeBridge(sampleSeed());
    const need = {
      name: "Hugo",
      program: "hugo",
      command: "brew install hugo",
      url: "https://gohugo.io/installation/",
    };
    b.setPreviewOutcome("site1", {
      state: "missing",
      generator: "hugo",
      needs: [need],
      limits: [],
    });
    await b.startPreview("site1");
    expect((await b.previewStatus("site1")).needs).toEqual([need]);
    b.setPreviewOutcome("site1", {
      state: "ready",
      generator: "hugo",
      url: "http://127.0.0.1:1",
      needs: [],
      limits: [],
    });
    await b.startPreview("site1");
    expect((await b.previewStatus("site1")).state).toBe("ready");
  });
  it("getCompleteSite drops the limits it can fix", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setPreviewOutcome("site1", {
      state: "ready",
      url: "http://127.0.0.1:1",
      needs: [],
      limits: [
        { kind: "large", text: "2 files over 1 MB", count: 2, fetchable: true },
        { kind: "submodule", text: "themes/t", fetchable: false },
      ],
    });
    await b.startPreview("site1");
    const st = await b.getCompleteSite("site1");
    expect(st.limits.map((l) => l.kind)).toEqual(["submodule"]);
  });
});

describe("fakeBridge checkDraft", () => {
  it("returns what was set for the draft's entry, else nothing to fix, and rejects a draft that is gone", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    expect(await b.checkDraft("site1", draft)).toEqual({ issues: [], entries: 1 });
    const issue = {
      check: "link" as const,
      ref,
      title: "Hello",
      detail: "Entry not found",
      line: 3,
      url: "/x/",
    };
    b.setDraftCheck(ref, { issues: [issue], entries: 1 });
    expect((await b.checkDraft("site1", draft)).issues).toEqual([issue]);
    await expect(b.checkDraft("site1", { ...draft, name: "posts/never" })).rejects.toThrow(
      /published or discarded/,
    );
  });
});

describe("fakeBridge offline and the queue", () => {
  it("a publish with no connection waits as a request and runs on the next sync", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const { draft } = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "New" } });
    b.setOffline(true);
    const r = await b.publish("site1", draft);
    expect(r).toMatchObject({ queued: true, mainRev: "" });
    expect(await b.queueCount("site1")).toBe(1);
    const q = await b.listQueue("site1");
    expect(q).toMatchObject({
      offline: true,
      items: [{ kind: "publish", state: "waiting", draft: draft.name }],
    });
    await expect(b.sync("site1")).rejects.toThrow(/offline/);
    b.setOffline(false);
    const s = await b.sync("site1");
    expect(s.published).toEqual([draft.name]);
    expect(await b.queueCount("site1")).toBe(0);
  });
  it("discards a queue item, and keeps the save-history choice", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setQueue("site1", {
      items: [
        {
          id: "save:posts/hello",
          kind: "save",
          draft: "posts/hello",
          entry: ref,
          title: "Hello",
          state: "blocked",
          reason: "changed on another device",
          since: "2026-11-19T10:00:00Z",
        },
      ],
      offline: false,
      needsSignIn: false,
    });
    await b.resolveDraft("site1", "posts/hello", "theirs");
    expect(await b.queueCount("site1")).toBe(0);
    await b.setSaveHistory("site1", "squash");
    expect((await b.listSites())[0].saveHistory).toBe("squash");
  });
});

describe("offline errors", () => {
  it("are recognised by the core's tag and shown without it", async () => {
    const { isOffline, errorText } = await import("@pressroom/bridge");
    const err = new Error("api: sync x: dial tcp: connection refused [offline]");
    expect(isOffline(err)).toBe(true);
    expect(errorText(err)).toBe("api: sync x: dial tcp: connection refused");
    expect(isOffline(new Error("repository is busy"))).toBe(false);
  });

  describe("fediverse", () => {
    const fedSeed = () => {
      const seed = sampleSeed();
      seed.fediverse = [
        {
          id: "fed1",
          instance: "https://masto.example.com",
          acct: "alice@masto.example.com",
          accountId: "1001",
          displayName: "Alice",
          avatar: "",
          createdAt: "2026-11-21T10:00:00Z",
        },
      ];
      seed.fediverseSites = {
        site1: {
          acct: "alice@masto.example.com",
          instance: "https://masto.example.com",
          url: "https://blog.example.com",
          key: "fediverse",
          collections: {
            posts: {
              post: "explicit",
              url: "/posts/{slug}/",
              template: "{title}\n\n{url}",
              visibility: "public",
            },
          },
        },
      };
      return seed;
    };

    it("posts an entry, then reports it posted with its replies", async () => {
      const b = createFakeBridge(fedSeed());
      expect((await b.getEntryFediverse("site1", ref)).state).toBe("ready");
      const prev = await b.previewFediversePost("site1", ref);
      const post = await b.postEntryToFediverse("site1", ref, { text: prev.text, visibility: "" });
      expect(post.url).toContain("https://masto.example.com/@alice/");
      b.setFediverseReplies(
        "site1",
        ref,
        [
          {
            id: "r1",
            url: "https://other.example/r1",
            authorAcct: "bob@other.example",
            authorName: "Bob",
            avatar: "",
            html: "<p>nice</p>",
            at: "2026-11-21T11:00:00Z",
          },
        ],
        { favourites: 3 },
      );
      const st = await b.getEntryFediverse("site1", ref);
      expect(st).toMatchObject({
        state: "posted",
        post,
        counts: { replies: 1, favourites: 3, boosts: 0 },
      });
      expect(st.replies).toHaveLength(1);
      await expect(
        b.postEntryToFediverse("site1", ref, { text: "again", visibility: "public" }),
      ).rejects.toThrow(/already posted/);
    });

    it("reports a deleted post and a refused sign-in", async () => {
      const b = createFakeBridge(fedSeed());
      await b.postEntryToFediverse("site1", ref, {
        text: "hi https://blog.example.com/posts/hello/",
        visibility: "public",
      });
      b.deleteFediversePost("site1", ref);
      expect(await b.getEntryFediverse("site1", ref)).toMatchObject({
        state: "posted",
        gone: true,
      });
      b.revokeFediverse("fed1");
      expect((await b.getEntryFediverse("site1", ref)).state).toBe("signedout");
    });

    it("refuses removing an account a site posts as, and signs in with a pasted code", async () => {
      const seed = fedSeed();
      seed.fediverseNeedsCode = true;
      const b = createFakeBridge(seed);
      await b.saveFediverseSettings("site1", {
        identityId: "fed1",
        url: "",
        collections: seed.fediverseSites!.site1.collections,
      });
      await expect(b.removeFediverse("fed1")).rejects.toThrow(/used by a site/);
      const si = await b.startFediverseSignIn("@bob@other.example");
      expect(si.needsCode).toBe(true);
      await expect(b.waitFediverseSignIn(si.id)).rejects.toThrow();
      const si2 = await b.startFediverseSignIn("other.example");
      await b.submitFediverseCode(si2.id, "abc");
      expect((await b.waitFediverseSignIn(si2.id)).acct).toBe("alice@other.example");
    });
  });
});

it("models note revisions independently and refuses stale edits", async () => {
  const b = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
  const note = await b.createNote({ body: "first", tags: [" Go ", "go"] });
  expect(note.title).toBe("Untitled note");
  expect(note.tags).toEqual(["Go"]);
  const same = await b.updateNote(note.id, note.revision, { body: "first" });
  expect(same.revision).toBe(note.revision);
  const changed = await b.updateNote(note.id, note.revision, { title: "Changed" });
  expect(changed.revision).not.toBe(note.revision);
  await expect(b.updateNote(note.id, note.revision, { body: "stale" })).rejects.toThrow(
    /changed elsewhere/,
  );
  expect((await b.getNote(note.id)).title).toBe("Changed");
});

it("models scratchpad extraction retries and rejects operation reuse", async () => {
  const b = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
  const pad = await b.getScratchpad();
  const input = {
    expectedRevision: pad.revision,
    body: "a😀b",
    selectedText: "😀",
    title: "Emoji",
    operationID: "op-1",
    start: 1,
    end: 3,
  };
  const first = await b.extractScratchpad(input);
  const retry = await b.extractScratchpad(input);
  expect(retry.note.id).toBe(first.note.id);
  expect(retry.note.body).toBe("😀");
  await expect(b.extractScratchpad({ ...input, title: "different" })).rejects.toThrow(
    /operation id is already used/,
  );
  await b.deleteNote(first.note.id, first.note.revision);
  await expect(b.extractScratchpad(input)).rejects.toThrow(/operation id is already used/);
});

describe("fakeBridge maps", () => {
  const scope: MapScope = {
    sites: [],
    library: { notes: true, saved: false },
    tags: [],
    seeds: [],
  };
  const entryKey = "entry:site1:content/posts/hello.md";
  const tagKey = "tag:news";
  const discovered: { nodes: MapNode[]; edges: MapEdge[] } = {
    nodes: [
      { key: entryKey, type: "entry", title: "Hello", note: "", color: "", url: "" },
      { key: tagKey, type: "tag", title: "news", note: "", color: "", url: "" },
    ],
    edges: [{ from: entryKey, to: tagKey, kind: "tag", reason: "tagged news", label: "" }],
  };
  const layout = { version: 1, positions: {}, view: { x: 0, y: 0, zoom: 1 } };
  // Maps live in the Library, so every map test starts with one.
  const withLibrary = () =>
    createFakeBridge({
      ...sampleSeed(),
      library: { repoUrl: "https://github.com/me/library.git", branch: "main" },
    });

  it("creates a map, lists it and reads it back", async () => {
    const b = withLibrary();
    expect((await b.listMaps()).maps).toEqual([]);
    const made = await b.createMap({ title: "Reading", purpose: "", scope });
    expect(made.title).toBe("Reading");
    expect(made.graph.nodes).toEqual([]);
    const list = await b.listMaps();
    expect(list.maps.map((m) => [m.id, m.title])).toEqual([[made.id, "Reading"]]);
    expect((await b.getMap(made.id)).revision).toBe(made.revision);
    expect((await b.createMap({ title: "  ", purpose: "", scope })).title).toBe("Untitled map");
  });

  it("rejects a write made with a stale revision", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Reading", purpose: "", scope });
    const edited = await b.saveMapLayout(made.id, made.revision, layout);
    expect(edited.revision).not.toBe(made.revision);
    const err = await b.saveMapLayout(made.id, made.revision, layout).catch((e: unknown) => e);
    expect(isMapStale(err)).toBe(true);
    await expect(b.deleteMap(made.id, made.revision)).rejects.toThrow(/changed elsewhere/);
  });

  it("merges saved layout positions: a key the layout does not mention keeps its place", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Merge", purpose: "", scope });
    const first = await b.saveMapLayout(made.id, made.revision, {
      version: 1,
      positions: { [entryKey]: { x: 1, y: 1 }, [tagKey]: { x: 2, y: 2 } },
      view: { x: 0, y: 0, zoom: 1 },
    });
    await b.saveMapLayout(made.id, first.revision, {
      version: 1,
      positions: { [entryKey]: { x: 9, y: 9 } },
      view: { x: 3, y: 4, zoom: 2 },
    });
    expect(b.maps.storedLayout(made.id).positions).toEqual({
      [entryKey]: { x: 9, y: 9 },
      [tagKey]: { x: 2, y: 2 },
    });
    expect(b.maps.storedLayout(made.id).view).toEqual({ x: 3, y: 4, zoom: 2 });
  });

  it("refreshes discovery, excludes and restores an edge, adds a planned node and saves the layout", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Notes", purpose: "", scope });
    b.maps.seedDiscovered(made.id, discovered);

    const refreshed = await b.refreshMap(made.id);
    expect(refreshed.revision).toBe(made.revision);
    expect(refreshed.graph.edges.map((e) => [e.from, e.to])).toEqual([[entryKey, tagKey]]);

    const edge = discovered.edges[0]!;
    const excluded = await b.editMap(made.id, refreshed.revision, [{ op: "excludeEdge", edge }]);
    expect(excluded.graph.edges).toEqual([]);
    expect(excluded.graph.excluded).toEqual([edge]);

    const restored = await b.editMap(made.id, excluded.revision, [{ op: "restoreEdge", edge }]);
    expect(restored.graph.edges.map((e) => e.kind)).toEqual(["tag"]);
    expect(restored.graph.excluded).toEqual([]);

    const planned = await b.editMap(made.id, restored.revision, [
      {
        op: "addNode",
        node: { key: "", type: "plan", title: "Draft essay", note: "", color: "", url: "" },
      },
    ]);
    expect(planned.graph.nodes.find((n) => n.type === "plan")).toMatchObject({
      title: "Draft essay",
      manual: true,
    });

    const laid = await b.saveMapLayout(made.id, planned.revision, {
      ...layout,
      positions: { [entryKey]: { x: 10, y: 20 } },
    });
    expect(laid.graph.nodes.find((n) => n.key === entryKey)).toMatchObject({ x: 10, y: 20 });
  });

  it("keeps an annotated edge discovery no longer finds, as vanished, until it is dismissed", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Notes", purpose: "", scope });
    b.maps.seedDiscovered(made.id, discovered);
    const refreshed = await b.refreshMap(made.id);
    const edge = discovered.edges[0]!;
    await b.editMap(made.id, refreshed.revision, [
      { op: "annotateEdge", edge, text: "still relevant" },
    ]);

    b.maps.seedDiscovered(made.id, { nodes: discovered.nodes, edges: [] });
    const gone = await b.refreshMap(made.id);
    expect(gone.graph.edges).toMatchObject([
      {
        from: entryKey,
        to: tagKey,
        kind: "tag",
        label: "still relevant",
        annotated: true,
        vanished: true,
        manual: false,
        excluded: false,
      },
    ]);

    const dismissed = await b.editMap(made.id, gone.revision, [{ op: "dismissEdge", edge }]);
    expect(dismissed.graph.edges).toEqual([]);
  });

  it("keeps the revision when an edit changes nothing", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Notes", purpose: "", scope });
    const none = await b.editMap(made.id, made.revision, []);
    expect(none.revision).toBe(made.revision);
    const unchanged = await b.editMap(made.id, none.revision, [
      { op: "restoreEdge", edge: discovered.edges[0]! },
    ]);
    expect(unchanged.revision).toBe(made.revision);
    const changed = await b.editMap(made.id, unchanged.revision, [
      {
        op: "addNode",
        node: { key: "", type: "plan", title: "Draft", note: "", color: "", url: "" },
      },
    ]);
    expect(changed.revision).not.toBe(made.revision);
  });

  it("keeps the revision when the layout is saved again unchanged, and still rejects an old revision", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Notes", purpose: "", scope });
    const saved = await b.saveMapLayout(made.id, made.revision, layout);
    expect(saved.revision).not.toBe(made.revision);
    const again = await b.saveMapLayout(made.id, saved.revision, layout);
    expect(again.revision).toBe(saved.revision);
    const stale = await b.saveMapLayout(made.id, made.revision, layout).catch((e: unknown) => e);
    expect(isMapStale(stale)).toBe(true);
  });

  it("rejects a layout with a non-finite position or view value", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Notes", purpose: "", scope });
    const nanZoom = { ...layout, view: { ...layout.view, zoom: Number.NaN } };
    const err = await b.saveMapLayout(made.id, made.revision, nanZoom).catch((e: unknown) => e);
    expect(isMapInvalid(err)).toBe(true);
    const nanPosition = { ...layout, positions: { [entryKey]: { x: Number.NaN, y: 0 } } };
    await expect(b.saveMapLayout(made.id, made.revision, nanPosition)).rejects.toThrow(
      /must be a finite number/,
    );
    expect((await b.getMap(made.id)).revision).toBe(made.revision);
  });

  it("keeps the revision when the scope is unchanged, and still refreshes discovery", async () => {
    const b = withLibrary();
    const made = await b.createMap({ title: "Notes", purpose: "", scope });
    b.maps.seedDiscovered(made.id, discovered);
    const same = await b.updateMapScope(made.id, made.revision, {
      ...scope,
      library: { saved: false, notes: true },
    });
    expect(same.revision).toBe(made.revision);
    expect(same.graph.edges).toHaveLength(1);
    const changed = await b.updateMapScope(made.id, same.revision, { ...scope, tags: ["news"] });
    expect(changed.revision).not.toBe(made.revision);
  });

  it("needs a Library, as the core does", async () => {
    const b = createFakeBridge();
    await expect(b.listMaps()).rejects.toThrow(/no library set up/);
    await expect(b.createMap({ title: "Notes", purpose: "", scope })).rejects.toThrow(
      /no library set up/,
    );
  });
});
