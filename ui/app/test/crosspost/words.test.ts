import { expect, test } from "vitest";
import type { CrossDest } from "@pressroom/bridge";
import { ruleSummary, ruleWord, statusOf, summaryOf } from "../../src/crosspost";

const dest = (o: Partial<CrossDest> = {}): CrossDest => ({
  id: "bluesky",
  name: "Bluesky",
  mode: "explicit",
  state: "ready",
  skipped: false,
  willAuto: false,
  ...o,
});

test("rules read as Never, Ask me and Always", () => {
  expect(ruleWord("off")).toBe("Never");
  expect(ruleWord("explicit")).toBe("Ask me");
  expect(ruleWord("auto")).toBe("Always");
  expect(ruleSummary("off")).toBe("Never sent");
  expect(ruleSummary("explicit")).toBe("Asks each time you publish");
  expect(ruleSummary("auto")).toBe("Sent every time you publish");
});

test("a posted destination offers the post", () => {
  const s = statusOf(dest({ state: "posted", post: { url: "https://x/1" } }));
  expect([s.word, s.mark, s.tone, s.action?.id]).toEqual(["Posted", "✓", "ok", "open"]);
});

test("signed out offers sign in and retry", () => {
  const s = statusOf(dest({ state: "signedout" }));
  expect([s.word, s.mark, s.tone, s.action?.label]).toEqual([
    "Signed out",
    "!",
    "warn",
    "Sign in and retry",
  ]);
});

test("skipped offers a post by hand and un-skip", () => {
  const s = statusOf(dest({ skipped: true }));
  expect(s.word).toBe("Skipped");
  expect(s.action).toEqual({ id: "post", label: "Post to Bluesky…" });
  expect(s.secondary?.id).toBe("unskip");
});

test("auto not skipped will post; explicit is not posted", () => {
  const will = statusOf(dest({ mode: "auto", willAuto: true }), { draft: true });
  expect([will.word, will.secondary?.id]).toEqual(["Will post", "skip"]);
  // Nothing is going to publish: an automatic destination that has no post is one to retry by hand.
  const retry = statusOf(dest({ mode: "auto", willAuto: true }));
  expect([retry.word, retry.action?.id]).toEqual(["Not posted", "post"]);
  expect(retry.reason).toMatch(/Always/);
  const none = statusOf(dest());
  expect([none.word, none.action?.id, none.secondary?.id]).toEqual(["Not posted", "post", "skip"]);
});

test("link not saved only saves the link", () => {
  const s = statusOf(dest({ state: "posted" }), { linkUnsaved: true });
  expect([s.word, s.action?.id]).toEqual(["Link not saved", "savelink"]);
  expect(s.reason).toMatch(/won't post again/);
});

test("over the limit and shortcodes ask for an edit", () => {
  const o = statusOf(dest(), { over: { count: 341, limit: 300 } });
  expect([o.word, o.action?.id]).toEqual(["Too long", "edit"]);
  expect(o.reason).toContain("341 of 300");
  const l = statusOf(dest({ id: "devto", name: "dev.to" }), { shortcodes: 2 });
  expect([l.word, l.action?.id]).toEqual(["Needs a look", "review"]);
});

test("every warning has a mark, and the summary counts", () => {
  const list = [
    statusOf(dest({ state: "posted" })),
    statusOf(dest({ state: "signedout" })),
    statusOf(dest()),
  ];
  for (const s of list) if (s.tone === "warn") expect(s.mark).not.toBe("");
  expect(summaryOf(list)).toBe("1 posted, 1 needs you");
  expect(summaryOf([])).toBe("Nothing to send");
});
