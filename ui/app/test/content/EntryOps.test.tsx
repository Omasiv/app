import { describe, expect, it, vi } from "vitest";
import { pick } from "../support/menu";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { EntryScreen } from "../../src/content/EntryScreen";
import { DeployStatus } from "../../src/content/DeployStatus";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import type { EntryRef } from "@pressroom/bridge";
import { closeReview, publishThroughReview } from "../support/review";

const hello: EntryRef = { collection: "posts", path: "content/posts/hello.md" };

async function setup(
  ref = hello,
  before?: (b: ReturnType<typeof createFakeBridge>) => Promise<unknown>,
) {
  const s = sampleSeed();
  const b = createFakeBridge(s);
  await before?.(b);
  const collections = s.schemas!.site1.collections;
  const opened: EntryRef[] = [];
  let gone = false;
  const user = userEvent.setup();
  const r = renderScreen(
    <EntryScreen
      bridge={b}
      siteId="site1"
      collection={collections[0]}
      entryRef={ref}
      collections={collections}
      onDirty={() => {}}
      onSaved={() => {}}
      onOpen={(x) => opened.push(x)}
      onGone={() => {
        gone = true;
      }}
    />,
  );
  await screen.findByRole("textbox", { name: /^Title$/ });
  return { b, user, opened, isGone: () => gone, r, collections };
}

describe("Entry operations", () => {
  it("deletes an entry through a draft and publishes the deletion", async () => {
    const { b, user, isGone } = await setup();
    await pick(user, "More actions", "Delete…");
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete entry" }),
    );
    expect(await screen.findByText(/deleted from the site when you publish/)).toBeTruthy();
    const list = await b.listEntries("site1", "posts");
    expect(list.entries.find((e) => e.ref.path === hello.path)?.pending).toBe("delete");
    expect((await b.listDrafts("site1"))[0].action).toBe("delete");
    await user.click(screen.getByRole("button", { name: "Publish the deletion" }));
    await publishThroughReview(user);
    await closeReview(user);
    await waitFor(() => expect(isGone()).toBe(true));
    expect((await b.listEntries("site1", "posts")).entries.map((e) => e.ref.path)).not.toContain(
      hello.path,
    );
  });

  it("moves an entry and opens it at its new path", async () => {
    const { b, user, opened } = await setup();
    await pick(user, "More actions", "Rename or move…");
    const d = within(screen.getByRole("alertdialog"));
    await user.clear(d.getByLabelText(/New slug/));
    await user.type(d.getByLabelText(/New slug/), "greetings");
    await user.selectOptions(d.getByLabelText(/Collection/), "pages");
    await user.click(d.getByRole("button", { name: "Move" }));
    await waitFor(() =>
      expect(opened).toEqual([{ collection: "pages", path: "content/pages/greetings.md" }]),
    );
    const old = await b.getEntry("site1", hello);
    expect(old).toMatchObject({
      pending: "move",
      readOnly: true,
      movedTo: { path: "content/pages/greetings.md" },
    });
    expect((await b.listDrafts("site1"))[0].action).toBe("move");
  });

  it("duplicates an entry", async () => {
    const { b, user, opened } = await setup();
    await pick(user, "More actions", "Duplicate…");
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Duplicate" }),
    );
    await waitFor(() => expect(opened[0]?.path).toBe("content/posts/hello-copy.md"));
    expect((await b.getEntry("site1", opened[0])).fields.title).toBe("Hello");
    expect((await b.getEntry("site1", hello)).source).toBe("main");
  });

  it("shows history, opens an old version and restores it as a draft", async () => {
    const { b, user } = await setup(hello, async (x) => {
      const e = await x.getEntry("site1", hello);
      await x.saveDirect("site1", { ref: hello, base: e.base, fields: { title: "Hello v2" } });
    });
    await user.click(screen.getByRole("button", { name: "Preview" }));
    await user.click(await screen.findByRole("tab", { name: "History" }));
    const h = within(await screen.findByRole("region", { name: "History" }));
    const rows = await h.findAllByRole("listitem");
    expect(rows).toHaveLength(2);
    await user.click(within(rows[1]).getAllByRole("button")[0]);
    const version = within(await screen.findByRole("dialog", { name: /^Version of/ }));
    await user.click(await version.findByText(/^Fields \(/));
    expect(version.getByText("title")).toBeTruthy();
    expect(version.getByText("Hello")).toBeTruthy();
    await user.click(version.getByRole("radio", { name: "Changes since" }));
    expect(version.getByText("Hello v2")).toBeTruthy();
    await user.click(version.getByRole("button", { name: "Restore as a draft" }));
    expect(await screen.findByText(/restored as a draft/)).toBeTruthy();
    const now = await b.getEntry("site1", hello);
    expect(now).toMatchObject({ source: "draft", fields: { title: "Hello" } });
  });
});

describe("DeployStatus", () => {
  it("shows the pill as one line: the dot and the words side by side in one button", async () => {
    const s = sampleSeed();
    s.deploys = { site1: { state: "pending", checks: [] } };
    render(<DeployStatus bridge={createFakeBridge(s)} siteId="site1" rev="r9" interval={10} />);
    const pill = (await screen.findByText("Deploying…")).closest("button")!;
    expect(pill.classList.contains("pr-deploy-pill")).toBe(true);
    expect([...pill.children].map((c) => c.className || c.textContent)).toEqual([
      "pr-deploy-dot",
      "Deploying…",
    ]);
  });

  it("opens the provider and the commit through real buttons", async () => {
    const s = sampleSeed();
    s.deploys = {
      site1: {
        state: "pending",
        url: "https://example.test/commit/1",
        checks: [{ name: "Workers Builds", state: "pending", url: "https://example.test/build" }],
      },
    };
    const b = createFakeBridge(s);
    const open = vi.fn(async () => {});
    b.openUrl = open;
    const user = userEvent.setup();
    render(<DeployStatus bridge={b} siteId="site1" rev="r9" interval={10} />);
    await user.click(await screen.findByRole("button", { name: "Deploying…" }));
    await user.click(screen.getByRole("button", { name: "Open Workers Builds" }));
    expect(open).toHaveBeenLastCalledWith("https://example.test/build");
    await user.click(screen.getByRole("button", { name: "Open the commit" }));
    expect(open).toHaveBeenLastCalledWith("https://example.test/commit/1");
  });

  it("polls until the deploy settles and lists the checks", async () => {
    const s = sampleSeed();
    s.deploys = {
      site1: {
        state: "pending",
        checks: [{ name: "netlify/deploy", state: "pending" }],
        denied: ["checks"],
      },
    };
    const b = createFakeBridge(s);
    const user = userEvent.setup();
    render(<DeployStatus bridge={b} siteId="site1" rev="r9" interval={10} />);
    expect(await screen.findByText("Deploying…")).toBeTruthy();
    s.deploys.site1 = {
      state: "success",
      checks: [{ name: "netlify/deploy", state: "success", detail: "Deploy ready" }],
    };
    // The fake reads the seed it was created with: swap the call to report success.
    b.deployStatus = async (_id, rev) => ({
      rev: rev ?? "",
      state: "success",
      checks: [{ name: "netlify/deploy", state: "success", detail: "Deploy ready" }],
    });
    expect(await screen.findByText("Deployed")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Deployed" }));
    expect(screen.getByText(/Deploy ready/)).toBeTruthy();
  });
});
