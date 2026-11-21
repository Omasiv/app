import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HealthReport, Link, LinkReport } from "@pressroom/bridge";
import { Health } from "../../src/health";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const NOW = Date.parse("2026-11-18T12:00:00Z");
const ref = (p: string) => ({ collection: "posts", path: p });
const health: HealthReport = {
  issues: [],
  entries: 2,
  checkedAt: "2026-11-18T11:59:50Z",
  rev: "r1",
  truncated: false,
  skipped: 0,
};
const link = (over: Partial<Link> = {}): Link => ({
  ref: ref("content/posts/older.md"),
  title: "Older",
  line: 12,
  bodyLine: 9,
  col: 4,
  text: "the guide",
  url: "/posts/gone/",
  kind: "internal",
  status: "broken",
  detail: "Entry not found",
  ...over,
});
const report = (links: Link[], over: Partial<LinkReport> = {}): LinkReport => ({
  links,
  total: links.length,
  unchecked: [],
  uncheckedExternal: 0,
  checkedAt: "2026-11-18T11:59:50Z",
  rev: "r1",
  truncated: false,
  ...over,
});
const conflictError = () =>
  new Error(
    "The entry changed since the check. Run the check again. [conflict:stale:content/posts/older.md]",
  );

function setup(r: LinkReport, opts: { timers?: boolean } = {}) {
  const b = createFakeBridge(sampleSeed());
  b.setHealth(health);
  b.setLinks(r);
  const onChanged = vi.fn();
  const user = userEvent.setup(opts.timers ? { advanceTimers: vi.advanceTimersByTime } : undefined);
  const view = renderScreen(
    <Health
      bridge={b}
      siteId="site1"
      onOpen={() => {}}
      onChanged={onChanged}
      onSettings={() => {}}
      now={() => NOW}
    />,
  );
  return { b, user, onChanged, view };
}
const calls = (b: ReturnType<typeof createFakeBridge>, m: string) =>
  b.calls.filter((c) => c.method === m);
const row = async (re: RegExp) =>
  (await screen.findAllByRole("listitem")).find((r) => re.test(r.textContent ?? ""))!;

describe("Check external links", () => {
  beforeEach(() => vi.useFakeTimers({ shouldAdvanceTime: true }));
  afterEach(() => vi.useRealTimers());

  it("starts the check, shows progress and Cancel, polls twice a second, and reloads when it ends", async () => {
    const { b, user } = setup(report([], { uncheckedExternal: 531 }), { timers: true });
    const start = await screen.findByRole("button", { name: "Check external links" });
    const before = calls(b, "checkLinks").length;
    await user.click(start);
    expect(calls(b, "startExternalCheck")).toHaveLength(1);
    expect(await screen.findByText("0 of 531")).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Check external links" }).hasAttribute("disabled"),
    ).toBe(true);
    b.setExternalProgress("site1", 340, 531);
    await act(() => vi.advanceTimersByTimeAsync(500));
    expect(await screen.findByText("340 of 531")).toBeTruthy();

    b.finishExternalCheck(
      report([link({ kind: "external", url: "https://gone.test/", detail: "404" })]),
    );
    await act(() => vi.advanceTimersByTimeAsync(500));
    expect(await screen.findByText("https://gone.test/")).toBeTruthy();
    expect(calls(b, "checkLinks").length).toBeGreaterThan(before);
    expect(screen.queryByRole("button", { name: "Cancel" })).toBeNull();
    expect(
      screen.getByRole("button", { name: "Check external links" }).hasAttribute("disabled"),
    ).toBe(false);
  });

  it("cancels the check", async () => {
    const { b, user } = setup(report([], { uncheckedExternal: 5 }), { timers: true });
    await user.click(await screen.findByRole("button", { name: "Check external links" }));
    await user.click(await screen.findByRole("button", { name: "Cancel" }));
    expect(calls(b, "cancelExternalCheck")).toHaveLength(1);
    await act(() => vi.advanceTimersByTimeAsync(500));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: "Cancel" })).toBeNull());
  });

  it("stops polling when the screen is left", async () => {
    const { b, user, view } = setup(report([], { uncheckedExternal: 5 }), { timers: true });
    await user.click(await screen.findByRole("button", { name: "Check external links" }));
    await act(() => vi.advanceTimersByTimeAsync(1000));
    view.unmount();
    const n = b.calls.length;
    await act(() => vi.advanceTimersByTimeAsync(3000));
    expect(b.calls.length).toBe(n);
  });
});

describe("Links tab after the pass ended while it was away", () => {
  it("loads the links again when the tab is opened again", async () => {
    const { b, user } = setup(report([], { uncheckedExternal: 3 }));
    await user.click(await screen.findByRole("button", { name: "Check external links" }));
    await screen.findByText("0 of 3");
    await user.click(screen.getByRole("tab", { name: "SEO" })); // the Links tab, and its polling, are gone
    b.finishExternalCheck(
      report([link({ kind: "external", url: "https://gone.test/", detail: "404" })]),
    );
    await user.click(screen.getByRole("tab", { name: "Links" }));
    expect(await screen.findByText("https://gone.test/")).toBeTruthy();
  });
});

describe("Link fixes", () => {
  it("forgets what was fixed when a sync brings a new revision", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setHealth(health);
    b.setLinks(report([link()]));
    const user = userEvent.setup();
    const props = { bridge: b, siteId: "site1", onOpen: () => {}, now: () => NOW };
    const view = renderScreen(<Health {...props} generation={0} />);
    await user.click(
      within(await row(/\/posts\/gone\//)).getByRole("button", { name: "Point to…" }),
    );
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    expect(await screen.findByText("Fixed in a draft. Publish to apply it.")).toBeTruthy();
    b.setLinks(report([link()])); // the draft was discarded elsewhere: the link is listed again
    view.rerender(<Health {...props} generation={1} />);
    await vi.waitFor(() =>
      expect(screen.queryByText("Fixed in a draft. Publish to apply it.")).toBeNull(),
    );
    expect(
      within(await row(/\/posts\/gone\//)).getByRole("button", { name: "Point to…" }),
    ).toBeTruthy();
  });

  it("points a broken internal link at an entry chosen from a filtered list", async () => {
    const { b, user, onChanged } = setup(report([link()]));
    await user.click(
      within(await row(/\/posts\/gone\//)).getByRole("button", { name: "Point to…" }),
    );
    const dialog = within(await screen.findByRole("dialog", { name: "Point to an entry" }));
    await user.type(dialog.getByRole("textbox", { name: "Find an entry" }), "hel");
    expect(dialog.queryByRole("button", { name: /Older/ })).toBeNull();
    await user.click(await dialog.findByRole("button", { name: /Hello/ }));
    await vi.waitFor(() => expect(calls(b, "fixLink")).toHaveLength(1));
    expect(calls(b, "fixLink")[0].args[1]).toEqual({
      ref: ref("content/posts/older.md"),
      bodyLine: 9,
      col: 4,
      old: "/posts/gone/",
      to: ref("content/posts/hello.md"),
    });
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(onChanged).toHaveBeenCalled();
    expect(await screen.findByText("Fixed in a draft. Publish to apply it.")).toBeTruthy();
  });

  it("says the entry changed when the fix is refused as stale, and changes nothing else", async () => {
    const { b, user } = setup(report([link()]));
    b.fail("fixLink", conflictError());
    await user.click(
      within(await row(/\/posts\/gone\//)).getByRole("button", { name: "Point to…" }),
    );
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    expect(
      await screen.findByText("The entry changed since the check. Run the check again."),
    ).toBeTruthy();
    expect(screen.queryByText("Fixed in a draft. Publish to apply it.")).toBeNull();
    expect(
      within(await row(/\/posts\/gone\//)).getByRole("button", { name: "Point to…" }),
    ).toBeTruthy();
  });

  it("lists the headings of the target for a missing heading and keeps the path", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setHealth(health);
    const target = ref("content/posts/hello.md");
    b.setHeadings(target, ["intro", "setup"]);
    b.setLinks(
      report([
        link({
          url: "/posts/hello/#nope",
          status: "anchor",
          detail: "Heading #nope not found",
          target,
        }),
      ]),
    );
    const user = userEvent.setup();
    renderScreen(<Health bridge={b} siteId="site1" onOpen={() => {}} now={() => NOW} />);
    await user.click(within(await row(/#nope/)).getByRole("button", { name: "Point to…" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Point to a heading" }));
    await user.click(await dialog.findByRole("button", { name: "#setup" }));
    await vi.waitFor(() => expect(calls(b, "fixLink")).toHaveLength(1));
    expect(calls(b, "fixLink")[0].args[1]).toMatchObject({
      old: "/posts/hello/#nope",
      new: "/posts/hello/#setup",
    });
  });

  it("updates a moved link to its new address in one click", async () => {
    const { b, user } = setup(
      report([
        link({
          url: "https://old.test/",
          kind: "external",
          status: "moved",
          detail: "Moved permanently",
          to: "https://new.test/",
        }),
      ]),
    );
    await user.click(
      within(await row(/old\.test/)).getByRole("button", { name: "Update to https://new.test/" }),
    );
    await vi.waitFor(() => expect(calls(b, "fixLink")).toHaveLength(1));
    expect(calls(b, "fixLink")[0].args[1]).toMatchObject({
      old: "https://old.test/",
      new: "https://new.test/",
    });
  });

  it("replaces a broken external link with its Wayback copy", async () => {
    const { b, user } = setup(
      report([link({ url: "https://gone.test/", kind: "external", detail: "404" })]),
    );
    await user.click(
      within(await row(/gone\.test/)).getByRole("button", { name: "Use Wayback copy" }),
    );
    await vi.waitFor(() => expect(calls(b, "fixLink")).toHaveLength(1));
    expect(calls(b, "waybackCopy")[0].args[0]).toBe("https://gone.test/");
    expect(calls(b, "fixLink")[0].args[1]).toMatchObject({
      old: "https://gone.test/",
      new: "https://web.archive.org/web/2020/https://gone.test/",
    });
  });

  it("says when there is no archived copy", async () => {
    const { b, user } = setup(
      report([link({ url: "https://gone.test/", kind: "external", detail: "404" })]),
    );
    b.fail("waybackCopy", new Error("no archived copy of https://gone.test/: not found"));
    await user.click(
      within(await row(/gone\.test/)).getByRole("button", { name: "Use Wayback copy" }),
    );
    expect(await screen.findByText("No archived copy found.")).toBeTruthy();
    expect(calls(b, "fixLink")).toHaveLength(0);
  });
});
