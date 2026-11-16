import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Drafts, timeAgo } from "./Drafts";
import { createFakeBridge, sampleSeed } from "./fakeBridge";

describe("Drafts", () => {
  it("lists drafts newest first and opens one", async () => {
    const b = createFakeBridge(sampleSeed());
    b.listDrafts = async () => [
      { draft: { name: "posts/hello", rev: "r2", entry: { collection: "posts", path: "content/posts/hello.md" } }, title: "Hello", collection: "posts", updatedAt: "2026-11-16T09:57:00Z", new: false },
      { draft: { name: "misc/config", rev: "r1", entry: { collection: "", path: "hugo.toml" } }, title: "hugo.toml", collection: "", updatedAt: "2026-11-15T10:00:00Z", new: false },
    ];
    const onOpen = vi.fn();
    const user = userEvent.setup();
    render(<Drafts bridge={b} siteId="site1" onOpen={onOpen} now={() => Date.parse("2026-11-16T10:00:00Z")} />);
    const items = within(await screen.findByRole("list", { name: /drafts/i })).getAllByRole("listitem");
    expect(items[0].textContent).toMatch(/Hello.*posts.*3 minutes ago/);
    expect(items[1].textContent).toMatch(/hugo\.toml.*1 day ago/);
    expect(within(items[1]).queryByRole("button")).toBeNull();
    await user.click(within(items[0]).getByRole("button"));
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
});
