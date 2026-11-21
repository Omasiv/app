import { describe, expect, it, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { DraftRef } from "@pressroom/bridge";
import { PublishMany, type PublishManyProps } from "../../src/content/PublishMany";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { setOnline } from "../support/online";

async function setup(over: Partial<PublishManyProps> = {}) {
  const b = createFakeBridge(sampleSeed());
  for (const [path, title] of [
    ["content/posts/hello.md", "Hello again"],
    ["content/posts/older.md", "Older again"],
  ]) {
    const e = await b.getEntry("site1", { collection: "posts", path });
    await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title } });
  }
  const drafts = (await b.listDrafts("site1"))
    .map((d) => d.draft)
    .sort((x, y) => x.name.localeCompare(y.name));
  const fns = { onClose: vi.fn(), onPublished: vi.fn() };
  const user = userEvent.setup();
  renderScreen(<PublishMany bridge={b} siteId="site1" drafts={drafts} {...fns} {...over} />);
  await screen.findByRole("dialog", { name: /Publish 2 changes/ });
  return { b, user, drafts, ...fns };
}
const publish = async (user: ReturnType<typeof userEvent.setup>) => {
  await vi.waitFor(() =>
    expect(screen.getByRole("button", { name: /^Publish/ })).toHaveProperty("disabled", false),
  );
  await user.click(screen.getByRole("button", { name: /^Publish/ }));
};
const published = (b: Awaited<ReturnType<typeof setup>>["b"]) =>
  b.calls.filter((c) => c.method === "publish").map((c) => (c.args[1] as DraftRef).entry.path);

describe("PublishMany", () => {
  it("lists a card per draft", async () => {
    await setup();
    expect(await screen.findByText("Hello again")).toBeTruthy();
    expect(await screen.findByText("Older again")).toBeTruthy();
    expect(screen.getByText(/Merges into main on octocat\/site/)).toBeTruthy();
  });

  it("publishes each draft once, in order, and marks each", async () => {
    const { b, user, drafts, onPublished } = await setup();
    await publish(user);
    await vi.waitFor(() => expect(onPublished).toHaveBeenCalledTimes(1));
    expect(published(b)).toEqual(drafts.map((d) => d.entry.path));
    expect(screen.getAllByText("Published")).toHaveLength(2);
    expect(await b.listDrafts("site1")).toEqual([]);
  });

  it("a draft that is behind reports its conflict and the others still publish", async () => {
    const { b, user } = await setup();
    b.editMainElsewhere("site1", "content/posts/hello.md", { title: "Theirs" });
    await publish(user);
    expect(await screen.findByText(/changed on the published site/)).toBeTruthy();
    await vi.waitFor(() => expect(screen.getAllByText("Published")).toHaveLength(1));
    expect(published(b)).toHaveLength(2);
    expect((await b.listDrafts("site1")).map((d) => d.draft.entry.path)).toEqual([
      "content/posts/hello.md",
    ]);
  });

  it("another error is shown beside its entry and the run goes on", async () => {
    const { b, user } = await setup();
    b.fail("publish", new Error("the host is not answering"));
    await publish(user);
    expect(await screen.findByText(/the host is not answering/)).toBeTruthy();
    await vi.waitFor(() => expect(screen.getAllByText("Published")).toHaveLength(1));
  });

  it("lists entries that have no draft as skipped", async () => {
    await setup({ skipped: [{ title: "Plain text", reason: "no draft to publish" }] });
    expect(screen.getByText(/Plain text/).textContent).toMatch(/no draft to publish/);
  });

  it("offline: Publish waits for a connection, and each draft says so", async () => {
    setOnline(false);
    try {
      const { b, user } = await setup();
      b.setOffline(true);
      expect(screen.getByText(/Publishing will wait until you're back online/)).toBeTruthy();
      const btn = screen.getByRole("button", { name: /^Publish when online/ });
      expect(btn).toHaveProperty("disabled", false);
      await user.click(btn);
      await vi.waitFor(() =>
        expect(screen.getAllByText("Will publish when you're back online").length).toBeGreaterThan(
          0,
        ),
      );
      expect(screen.queryByText("Published")).toBeNull();
      expect(await b.queueCount("site1")).toBeGreaterThan(0);
    } finally {
      setOnline(true);
    }
  });

  it("Ctrl+Enter publishes", async () => {
    const { b, user } = await setup();
    await screen.findByText("Hello again");
    await user.keyboard("{Control>}{Enter}{/Control}");
    await vi.waitFor(() => expect(published(b)).toHaveLength(2));
  });

  it("Close after publishing calls onClose", async () => {
    const { user, onClose } = await setup();
    await publish(user);
    await within(await screen.findByRole("dialog")).findAllByText("Published");
    await user.click(await screen.findByRole("button", { name: "Close" }));
    expect(onClose).toHaveBeenCalled();
  });

  it("one unreadable draft does not block the others", async () => {
    const b = createFakeBridge(sampleSeed());
    for (const [path, title] of [
      ["content/posts/hello.md", "Hello again"],
      ["content/posts/older.md", "Older again"],
    ]) {
      const e = await b.getEntry("site1", { collection: "posts", path });
      await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title } });
    }
    const drafts = (await b.listDrafts("site1"))
      .map((d) => d.draft)
      .sort((x, y) => x.name.localeCompare(y.name));
    b.fail("getEntry", new Error("cannot read this one"), 1);
    const onPublished = vi.fn();
    const user = userEvent.setup();
    renderScreen(
      <PublishMany
        bridge={b}
        siteId="site1"
        drafts={drafts}
        onClose={vi.fn()}
        onPublished={onPublished}
      />,
    );
    expect(await screen.findByText(/cannot read this one/)).toBeTruthy();
    await publish(user);
    await vi.waitFor(() => expect(onPublished).toHaveBeenCalledTimes(1));
    expect(published(b)).toHaveLength(1);
    expect(screen.getByText(/Not published: couldn't be read/)).toBeTruthy();
  });

  it("onPublished says which drafts did not publish", async () => {
    const { b, user, onPublished } = await setup();
    b.editMainElsewhere("site1", "content/posts/hello.md", { title: "Theirs" });
    await publish(user);
    await vi.waitFor(() => expect(onPublished).toHaveBeenCalledWith(["content/posts/hello.md"]));
  });
});
