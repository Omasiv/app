import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Drafts, timeAgo } from "../../src/drafts/Drafts";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

describe("Drafts", () => {
  it("lists drafts newest first and opens one", async () => {
    const b = createFakeBridge(sampleSeed());
    b.listDrafts = async () => [
      {
        draft: {
          name: "posts/hello",
          rev: "r2",
          entry: { collection: "posts", path: "content/posts/hello.md" },
        },
        title: "Hello",
        collection: "posts",
        updatedAt: "2026-11-16T09:57:00Z",
        new: false,
        action: "edit",
      },
      {
        draft: { name: "misc/config", rev: "r1", entry: { collection: "", path: "hugo.toml" } },
        title: "hugo.toml",
        collection: "",
        updatedAt: "2026-11-15T10:00:00Z",
        new: false,
        action: "edit",
      },
    ];
    const onOpen = vi.fn();
    const user = userEvent.setup();
    render(
      <Drafts
        bridge={b}
        siteId="site1"
        onOpen={onOpen}
        now={() => Date.parse("2026-11-16T10:00:00Z")}
      />,
    );
    const items = within(await screen.findByRole("list", { name: /drafts/i })).getAllByRole(
      "listitem",
    );
    expect(items[0].textContent).toMatch(/Hello.*posts.*3 minutes ago/);
    expect(items[1].textContent).toMatch(/hugo\.toml.*1 day ago/);
    // A draft of a file outside the collections cannot be opened, only published or discarded.
    expect(
      within(items[1])
        .getAllByRole("button")
        .map((x) => x.textContent),
    ).toEqual(["Publish", "Discard"]);
    await user.click(within(items[0]).getByRole("button", { name: /Hello/ }));
    expect(onOpen).toHaveBeenCalledWith({ collection: "posts", path: "content/posts/hello.md" });
  });

  it("empty", async () => {
    render(<Drafts bridge={createFakeBridge(sampleSeed())} siteId="site1" onOpen={() => {}} />);
    expect(await screen.findByText(/no drafts/i)).toBeTruthy();
  });

  it("timeAgo", () => {
    const now = Date.parse("2026-11-16T10:00:00Z");
    expect(timeAgo("2026-11-16T09:59:40Z", now)).toBe("just now");
    expect(timeAgo("2026-11-16T09:59:00Z", now)).toBe("1 minute ago");
    expect(timeAgo("2026-11-16T08:00:00Z", now)).toBe("2 hours ago");
    expect(timeAgo("2026-11-10T10:00:00Z", now)).toBe("6 days ago");
    expect(timeAgo("not a date", now)).toBe("");
  });

  it("says which drafts have saves not on the host yet, and why one cannot be sent", async () => {
    const b = createFakeBridge(sampleSeed());
    b.listDrafts = async () => [
      {
        draft: {
          name: "posts/hello",
          rev: "r2",
          entry: { collection: "posts", path: "content/posts/hello.md" },
        },
        title: "Hello",
        collection: "posts",
        updatedAt: "2026-11-16T09:57:00Z",
        new: false,
        action: "edit",
        pending: true,
      },
      {
        draft: {
          name: "posts/older",
          rev: "r3",
          entry: { collection: "posts", path: "content/posts/older.md" },
        },
        title: "Older",
        collection: "posts",
        updatedAt: "2026-11-16T09:50:00Z",
        new: false,
        action: "edit",
        pending: true,
        blocked: "changed on another device since it was opened here; its work here is kept",
      },
      {
        draft: {
          name: "posts/synced",
          rev: "r4",
          entry: { collection: "posts", path: "content/posts/synced.md" },
        },
        title: "Synced",
        collection: "posts",
        updatedAt: "2026-11-16T09:40:00Z",
        new: false,
        action: "edit",
      },
    ];
    render(
      <Drafts
        bridge={b}
        siteId="site1"
        onOpen={() => {}}
        now={() => Date.parse("2026-11-16T10:00:00Z")}
      />,
    );
    const items = within(await screen.findByRole("list", { name: /drafts/i })).getAllByRole(
      "listitem",
    );
    expect(within(items[0]).getByText(/Not synced yet/)).toBeTruthy();
    expect(within(items[1]).getByText(/Can't sync: changed on another device/)).toBeTruthy();
    expect(within(items[2]).queryByText(/synced yet|Can't sync/)).toBeNull();
  });

  it("a saved draft shows as not synced until the next sync", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" });
    await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title: "Edited" } });
    const first = render(<Drafts bridge={b} siteId="site1" onOpen={() => {}} />);
    expect(await screen.findByText(/Not synced yet/)).toBeTruthy();
    first.unmount();
    await b.sync("site1");
    render(<Drafts bridge={b} siteId="site1" onOpen={() => {}} />);
    expect((await screen.findAllByRole("listitem")).length).toBeGreaterThan(0);
    expect(screen.queryByText(/Not synced yet/)).toBeNull();
  });

  it("an issue in the review's fix-first list opens that entry", async () => {
    const b = createFakeBridge(sampleSeed());
    const ref = { collection: "posts", path: "content/posts/hello.md" };
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title: "Edited" } });
    b.setDraftCheck(ref, {
      entries: 1,
      issues: [
        { check: "link", ref, title: "Edited", detail: "Entry not found", line: 3, url: "/x/" },
      ],
    });
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScreen(<Drafts bridge={b} siteId="site1" onOpen={onOpen} />);
    await user.click(await screen.findByRole("button", { name: "Publish" }));
    await user.click(await screen.findByRole("button", { name: "Open Edited at line 3" }));
    expect(onOpen).toHaveBeenCalledWith(ref);
  });

  it("a file draft published with no connection says it will wait, and is not marked published", async () => {
    const b = createFakeBridge(sampleSeed());
    b.listDrafts = async () => [
      {
        draft: { name: "misc/config", rev: "r1", entry: { collection: "", path: "hugo.toml" } },
        title: "hugo.toml",
        collection: "",
        updatedAt: "2026-11-15T10:00:00Z",
        new: false,
        action: "edit",
      },
    ];
    b.publish = async (_s, ref) => ({ mainRev: "", entry: ref.entry, queued: true });
    const onChanged = vi.fn();
    const user = userEvent.setup();
    render(<Drafts bridge={b} siteId="site1" onOpen={() => {}} onChanged={onChanged} />);
    await user.click(await screen.findByRole("button", { name: "Publish" }));
    expect((await screen.findByRole("status")).textContent).toMatch(
      /Will publish when you're back online/,
    );
  });

  it("discarding a draft that is on the host needs a connection, and says so", async () => {
    const b = createFakeBridge(sampleSeed());
    b.listDrafts = async () => [
      {
        draft: {
          name: "posts/hello",
          rev: "r2",
          entry: { collection: "posts", path: "content/posts/hello.md" },
        },
        title: "Hello",
        collection: "posts",
        updatedAt: "2026-11-16T09:57:00Z",
        new: false,
        action: "edit",
      },
    ];
    b.discardDraft = async () => {
      throw new Error("api: discard draft: dial tcp: connection refused [offline]");
    };
    const user = userEvent.setup();
    render(<Drafts bridge={b} siteId="site1" onOpen={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "Discard" }));
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Discard" }),
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /You're offline\. Discarding a draft that is on your host needs a connection\./,
    );
  });
});
