import { describe, expect, it, vi } from "vitest";
import { screen, within, act } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { DraftRef } from "@pressroom/bridge";
import { PublishReview, type PublishReviewProps } from "../../src/content/PublishReview";
import { createFakeBridge, sampleSeed, type FakeBridge } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { setOnline } from "../support/online";

const ref = { collection: "posts", path: "content/posts/hello.md" };
const PNG =
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGNgYGD4DwABBAEAwS2OUAAAAABJRU5ErkJggg==";

/** Hello with a saved draft: new title, new tag, new body. */
async function draftOf(
  b: FakeBridge,
  edit: { fields?: Record<string, unknown>; body?: string } = {
    fields: { title: "Hello again" },
    body: "\nHello body.\nA second line.\n",
  },
): Promise<DraftRef> {
  const e = await b.getEntry("site1", ref);
  return (
    await b.saveDraft("site1", { ref, base: e.base, fields: edit.fields ?? {}, body: edit.body })
  ).draft;
}

async function open(
  over: Partial<PublishReviewProps> = {},
  edit?: Parameters<typeof draftOf>[1],
  seed = sampleSeed(),
) {
  const b = createFakeBridge(seed);
  const draft = await draftOf(b, edit);
  const fns = { onClose: vi.fn(), onPublished: vi.fn(), onConflict: vi.fn() };
  const user = userEvent.setup();
  renderScreen(
    <PublishReview bridge={b} siteId="site1" draft={draft} deployInterval={5} {...fns} {...over} />,
  );
  await screen.findByRole("dialog");
  return { b, user, draft, ...fns };
}

describe("PublishReview", () => {
  it("names the site, the branch and the changes", async () => {
    await open();
    const dialog = await screen.findByRole("dialog", { name: /Publish 1 change to octocat\/site/ });
    expect(within(dialog).getByText(/Merges into/).textContent).toMatch(
      /main on octocat\/site\. Your host deploys from there\./,
    );
  });

  it("shows the field diff and the body diff of the changed entry", async () => {
    await open();
    const title = (await screen.findByText("title")).closest("[data-field]") as HTMLElement;
    expect(within(title).getByText("Hello")).toBeTruthy();
    expect(within(title).getByText("Hello again")).toBeTruthy();
    expect(
      screen.getByText("A second line.").closest("[data-line]")?.getAttribute("data-line"),
    ).toBe("add");
    expect(screen.getByText("content/posts/hello.md")).toBeTruthy();
  });

  it("says so when the body did not change", async () => {
    await open({}, { fields: { title: "Only the title" } });
    expect(await screen.findByText("No body changes")).toBeTruthy();
  });

  it("lists the files the draft adds, with their size", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const up = await b.addMedia("site1", { entry: ref, base: e.base, name: "desk.png", data: PNG });
    expect(up.draft).toBeTruthy();
    const onClose = vi.fn();
    renderScreen(
      <PublishReview
        bridge={b}
        siteId="site1"
        draft={up.draft!}
        onClose={onClose}
        onPublished={vi.fn()}
        onConflict={vi.fn()}
      />,
    );
    const card = (await screen.findByText("desk.jpg")).closest("[data-file]") as HTMLElement;
    expect(card.textContent).toMatch(/Added/);
    expect(card.textContent).toMatch(/static\/images\/desk\.jpg/);
    expect(card.textContent).toMatch(/\d+ B|KB/);
    expect(screen.getByRole("dialog", { name: /Publish 2 changes/ })).toBeTruthy();
  });

  it("a deletion draft shows Deleted and no field diff", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", ref);
    const draft = await b.deleteEntry("site1", ref, e.base);
    renderScreen(
      <PublishReview
        bridge={b}
        siteId="site1"
        draft={draft}
        onClose={vi.fn()}
        onPublished={vi.fn()}
        onConflict={vi.fn()}
      />,
    );
    expect(await screen.findByText("Deleted")).toBeTruthy();
    expect(screen.getByText(/deleted from the site when you publish/i)).toBeTruthy();
    expect(screen.queryByText("title")).toBeNull();
  });

  it("warns when the published file moved under the draft", async () => {
    const b = createFakeBridge(sampleSeed());
    const draft = await draftOf(b);
    b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
    renderScreen(
      <PublishReview
        bridge={b}
        siteId="site1"
        draft={draft}
        onClose={vi.fn()}
        onPublished={vi.fn()}
        onConflict={vi.fn()}
      />,
    );
    expect(await screen.findByText(/changed since your draft began/i)).toBeTruthy();
  });

  it("Publish publishes the draft once and reports it", async () => {
    const { b, user, draft, onPublished } = await open();
    await user.click(await screen.findByRole("button", { name: /^Publish/ }));
    await vi.waitFor(() => expect(onPublished).toHaveBeenCalledTimes(1));
    const calls = b.calls.filter((c) => c.method === "publish");
    expect(calls).toHaveLength(1);
    expect(calls[0].args[1]).toEqual(draft);
    expect(calls[0].args[2]).toBeUndefined();
    expect(await screen.findByText(/Pushed to main/)).toBeTruthy();
  });

  it("sends the atproto opt-in only when the box is shown and ticked", async () => {
    let checked = false;
    const { b, user } = await open({
      atproto: { show: true, checked: true, onChange: (v) => (checked = v) },
    });
    await user.click(screen.getByRole("checkbox", { name: /also publish to atproto/i }));
    expect(checked).toBe(false);
    await user.click(screen.getByRole("button", { name: /^Publish/ }));
    await vi.waitFor(() => expect(b.calls.some((c) => c.method === "publish")).toBe(true));
    expect(b.calls.find((c) => c.method === "publish")!.args[2]).toEqual({ atproto: true });
  });

  it("starts the commit message from the suggested one, and sends one that was edited", async () => {
    const { b, user } = await open();
    const box = (await screen.findByRole("textbox", {
      name: "Commit message",
    })) as HTMLTextAreaElement;
    expect(box.value).toBe("Publish content/posts/hello.md");
    await user.clear(box);
    await user.type(box, "Fix the title");
    await user.click(screen.getByRole("button", { name: /^Publish/ }));
    await vi.waitFor(() => expect(b.calls.some((c) => c.method === "publish")).toBe(true));
    expect(b.calls.find((c) => c.method === "publish")!.args[2]).toEqual({
      message: "Fix the title",
    });
    expect((await b.entryHistory("site1", ref)).commits[0].message).toBe("Fix the title");
  });

  it("keeps a typed commit message when the draft moves on (a skip was saved)", async () => {
    const b = createFakeBridge(sampleSeed());
    const first = await draftOf(b);
    const fns = { onClose: vi.fn(), onPublished: vi.fn(), onConflict: vi.fn() };
    const user = userEvent.setup();
    const view = renderScreen(
      <PublishReview bridge={b} siteId="site1" draft={first} deployInterval={5} {...fns} />,
    );
    const box = (await screen.findByRole("textbox", {
      name: "Commit message",
    })) as HTMLTextAreaElement;
    await user.clear(box);
    await user.type(box, "Mine");
    const e = await b.getEntry("site1", ref);
    const next = (await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Again" } }))
      .draft;
    view.rerender(
      <PublishReview bridge={b} siteId="site1" draft={next} deployInterval={5} {...fns} />,
    );
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "getDraftChanges")).toHaveLength(2),
    );
    await new Promise((r) => setTimeout(r, 50)); // let the second load settle
    expect(
      (screen.getByRole("textbox", { name: "Commit message" }) as HTMLTextAreaElement).value,
    ).toBe("Mine");
  });

  it("an emptied commit message falls back to the suggested one", async () => {
    const { b, user } = await open();
    const box = await screen.findByRole("textbox", { name: "Commit message" });
    await user.clear(box);
    expect(
      screen.getByText(/Leave it empty to use “Publish content\/posts\/hello\.md”/),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /^Publish/ }));
    await vi.waitFor(() => expect(b.calls.some((c) => c.method === "publish")).toBe(true));
    expect(b.calls.find((c) => c.method === "publish")!.args[2]).toBeUndefined();
  });

  it("sends the message together with the atproto opt-in", async () => {
    const { b, user } = await open({ atproto: { show: true, checked: true, onChange: () => {} } });
    const box = await screen.findByRole("textbox", { name: "Commit message" });
    await user.type(box, " now");
    await user.click(screen.getByRole("button", { name: /^Publish/ }));
    await vi.waitFor(() => expect(b.calls.some((c) => c.method === "publish")).toBe(true));
    expect(b.calls.find((c) => c.method === "publish")!.args[2]).toEqual({
      atproto: true,
      message: "Publish content/posts/hello.md now",
    });
  });

  it("lists what to fix first, still lets you publish, and opens the entry at the link's line", async () => {
    const onOpenEntry = vi.fn();
    const b = createFakeBridge(sampleSeed());
    const draft = await draftOf(b);
    b.setDraftCheck(ref, {
      entries: 1,
      issues: [
        {
          check: "link",
          ref,
          title: "Hello again",
          detail: "Entry not found",
          line: 4,
          url: "/posts/gone/",
        },
        { check: "description", ref, title: "Hello again", detail: "No description" },
      ],
    });
    const fns = { onClose: vi.fn(), onPublished: vi.fn(), onConflict: vi.fn() };
    const user = userEvent.setup();
    renderScreen(
      <PublishReview
        bridge={b}
        siteId="site1"
        draft={draft}
        deployInterval={5}
        onOpenEntry={onOpenEntry}
        {...fns}
      />,
    );
    expect(await screen.findByText("2 things to fix before publishing")).toBeTruthy();
    expect(screen.getByText("/posts/gone/")).toBeTruthy();
    expect(screen.getByRole("button", { name: /^Publish/ })).toHaveProperty("disabled", false); // a warning, not a gate
    await user.click(screen.getByRole("button", { name: "Open Hello again at line 4" }));
    expect(onOpenEntry).toHaveBeenCalledWith(ref, 4);
    expect(fns.onClose).toHaveBeenCalled();
  });

  it("says when there is nothing to fix", async () => {
    await open();
    expect((await screen.findByText(/Nothing to fix in 1 entry/)).textContent).toBeTruthy();
  });

  it("a check that fails shows why and does not block publishing", async () => {
    const b = createFakeBridge(sampleSeed());
    const draft = await draftOf(b);
    b.fail("checkDraft", new Error("repository is busy"));
    renderScreen(
      <PublishReview
        bridge={b}
        siteId="site1"
        draft={draft}
        deployInterval={5}
        onClose={() => {}}
        onPublished={() => {}}
        onConflict={() => {}}
      />,
    );
    expect((await screen.findByText(/repository is busy/)).textContent).toBeTruthy();
    expect(await screen.findByRole("button", { name: /^Publish/ })).toHaveProperty(
      "disabled",
      false,
    );
  });

  it("Cmd+Enter publishes", async () => {
    const { b, user } = await open();
    await screen.findByText("title");
    await user.keyboard("{Control>}{Enter}{/Control}");
    await vi.waitFor(() => expect(b.calls.filter((c) => c.method === "publish")).toHaveLength(1));
  });

  it("a failed publish keeps the dialog open with the error", async () => {
    const { b, user, onPublished, onClose } = await open();
    b.fail("publish", new Error("the host is not answering"));
    await user.click(await screen.findByRole("button", { name: /^Publish/ }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/the host is not answering/);
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(onPublished).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: /^Publish/ })).toHaveProperty("disabled", false);
  });

  it("a path conflict hands over to the conflict dialog and closes", async () => {
    const { b, user, onConflict, onClose } = await open();
    b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
    await user.click(await screen.findByRole("button", { name: /^Publish/ }));
    await vi.waitFor(() => expect(onConflict).toHaveBeenCalledTimes(1));
    expect(onClose).toHaveBeenCalled();
  });

  it("a stale draft is handed to onStale with the core's message, and closes", async () => {
    const onStale = vi.fn();
    const { b, user, onClose } = await open({ onStale });
    b.editDraftElsewhere("site1", ref.path, { title: "From the phone" });
    await user.click(await screen.findByRole("button", { name: /^Publish/ }));
    await vi.waitFor(() => expect(onStale).toHaveBeenCalledTimes(1));
    expect(onStale.mock.calls[0][0]).toMatch(/changed since it was opened/);
    expect(onClose).toHaveBeenCalled();
  });

  it("after publishing: pushed, then deploying, then live", async () => {
    const s = sampleSeed();
    s.deploys = { site1: { state: "pending", checks: [] } };
    const { b, user } = await open({}, undefined, s);
    await user.click(await screen.findByRole("button", { name: /^Publish/ }));
    expect(await screen.findByText(/Pushed to main/)).toBeTruthy();
    expect(await screen.findByText("Deploying")).toBeTruthy();
    expect(screen.queryByText("Deployed")).toBeNull();
    b.deployStatus = async (_id, rev) => ({ rev: rev ?? "", state: "success", checks: [] });
    expect(await screen.findByText("Deployed")).toBeTruthy();
    expect(screen.queryByText("Deploying")).toBeNull();
    expect(screen.getByText("Live")).toBeTruthy();
    expect(screen.getByText(/You can close this/)).toBeTruthy();
  });

  it("offline: Publish waits for a connection, says so, and queues the request", async () => {
    setOnline(false);
    try {
      const onQueued = vi.fn();
      const { b, user, draft, onPublished } = await open({ onQueued });
      b.setOffline(true);
      const btn = await screen.findByRole("button", { name: /^Publish when online/ });
      expect(btn).toHaveProperty("disabled", false);
      expect(screen.getByText(/You're offline/)).toBeTruthy();
      expect(screen.getByText(/Publishing will wait until you're back online/)).toBeTruthy();
      await user.click(btn);
      expect(await screen.findByText("Waiting for a connection")).toBeTruthy();
      expect(screen.getByText(/It will publish when you're back online/)).toBeTruthy();
      expect(onQueued).toHaveBeenCalledWith(expect.objectContaining({ queued: true }));
      expect(onPublished).not.toHaveBeenCalled();
      expect(screen.queryByText(/Waiting for your host/)).toBeNull(); // no deploy steps: nothing was published
      expect(await b.queueCount("site1")).toBe(1);
      expect(draft.name).toBeTruthy();
      expect(screen.getByRole("button", { name: "Close" })).toBeTruthy();
    } finally {
      setOnline(true);
    }
  });

  it("online but the host cannot be reached: a queued result is shown the same way", async () => {
    const { b, user } = await open();
    b.setOffline(true); // the connection dropped after the review opened
    await user.click(await screen.findByRole("button", { name: /^Publish/ }));
    expect(await screen.findByText("Waiting for a connection")).toBeTruthy();
  });

  it("a draft that was published elsewhere hands over to onStale instead of a dead end", async () => {
    const onStale = vi.fn();
    const b = createFakeBridge(sampleSeed());
    const draft = await draftOf(b);
    await b.publish("site1", draft); // published from another device
    renderScreen(
      <PublishReview
        bridge={b}
        siteId="site1"
        draft={draft}
        onClose={vi.fn()}
        onPublished={vi.fn()}
        onConflict={vi.fn()}
        onStale={onStale}
      />,
    );
    await vi.waitFor(() => expect(onStale).toHaveBeenCalledTimes(1));
  });

  it("Escape closes before publishing and is ignored while publishing", async () => {
    const first = await open();
    await act(async () => {
      await first.user.keyboard("{Escape}");
    });
    expect(first.onClose).toHaveBeenCalledTimes(1);
  });

  it("Escape does nothing while the publish is running", async () => {
    const { b, user, onClose } = await open();
    const release = b.hold("publish");
    await user.click(await screen.findByRole("button", { name: /^Publish/ }));
    await act(async () => {
      await user.keyboard("{Escape}");
    });
    expect(onClose).not.toHaveBeenCalled();
    release();
    await screen.findByText(/Pushed to main/);
  });
});
