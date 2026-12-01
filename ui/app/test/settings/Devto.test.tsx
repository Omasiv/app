import { describe, expect, it } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { DevtoIdentity, DevtoSettings } from "@omasiv/bridge";
import { DevtoIdentities } from "../../src/settings/DevtoIdentities";
import { OpenWeb } from "../../src/settings/OpenWeb";
import { DevtoPost } from "../../src/content/DevtoPost";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const acct: DevtoIdentity = {
  id: "devto",
  username: "tester",
  label: "@tester",
  createdAt: "2026-11-22T00:00:00Z",
};
const URL = "https://blog.example.com";

describe("DevtoIdentities", () => {
  it("adds the account from an API key", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    render(<DevtoIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    fireEvent.change(await screen.findByLabelText("API key"), { target: { value: "secret" } });
    await waitFor(() =>
      expect(
        (
          within(screen.getByRole("dialog")).getByRole("button", {
            name: "Add account",
          }) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Add account" }),
    );
    expect(await screen.findByText("Connected")).toBeTruthy();
    expect((await b.listDevto())[0].username).toBe("tester");
  });

  it("adds a second account beside the first", async () => {
    const b = createFakeBridge({ ...sampleSeed(), devto: acct });
    const user = userEvent.setup();
    render(<DevtoIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    fireEvent.change(screen.getByLabelText("API key"), { target: { value: "key-worker" } });
    await waitFor(() =>
      expect(
        (
          within(screen.getByRole("dialog")).getByRole("button", {
            name: "Add account",
          }) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Add account" }),
    );
    expect(await screen.findByText("@worker")).toBeTruthy();
    expect(screen.getByText("@tester")).toBeTruthy();
    expect((await b.listDevto()).map((x) => x.username)).toEqual(["tester", "worker"]);
  });

  it("adding a key for an account already listed keeps one row for it", async () => {
    const b = createFakeBridge({ ...sampleSeed(), devto: acct });
    const user = userEvent.setup();
    render(<DevtoIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    fireEvent.change(screen.getByLabelText("API key"), { target: { value: "secret" } });
    await waitFor(() =>
      expect(
        (
          within(screen.getByRole("dialog")).getByRole("button", {
            name: "Add account",
          }) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Add account" }),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(screen.getAllByText("@tester")).toHaveLength(1);
    expect(await b.listDevto()).toHaveLength(1);
  });

  it("shows why dev.to refused a key", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    render(<DevtoIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    fireEvent.change(await screen.findByLabelText("API key"), { target: { value: "wrong" } });
    await waitFor(() =>
      expect(
        (
          within(screen.getByRole("dialog")).getByRole("button", {
            name: "Add account",
          }) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Add account" }),
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(/refused/);
    expect(await b.listDevto()).toEqual([]);
  });

  it("removes the account after asking", async () => {
    const b = createFakeBridge({ ...sampleSeed(), devto: acct });
    const user = userEvent.setup();
    render(<DevtoIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Remove @tester" }));
    const strip = within(screen.getByRole("group", { name: "Remove @tester" }));
    await user.click(strip.getByRole("button", { name: "Remove" }));
    await waitFor(async () => expect(await b.listDevto()).toEqual([]));
  });
});

describe("Open web: dev.to", () => {
  it("turns dev.to on with its options, and has no post text to write", async () => {
    const b = createFakeBridge({ ...sampleSeed(), devto: acct });
    const site = (await b.listSites())[0];
    renderScreen(
      <OpenWeb
        bridge={b}
        site={site}
        onChanged={() => undefined}
        onOpenServices={() => undefined}
      />,
    );
    const user = userEvent.setup();
    await screen.findByRole("region", { name: "Cross-post" });
    await user.click(screen.getByRole("button", { name: "Set up dev.to" }));
    const panel = within(screen.getByRole("group", { name: "dev.to settings" }));
    await user.type(panel.getByLabelText("Site address"), URL);
    await user.click(
      within(panel.getByRole("radiogroup", { name: "Cross-post mode for posts" })).getByRole(
        "radio",
        { name: "Ask me" },
      ),
    );
    expect(panel.queryByLabelText("Post text for posts")).toBeNull();
    expect(panel.getByText(/saved as a draft on dev\.to/i)).toBeTruthy();
    await user.click(panel.getByLabelText("Publish at once instead of saving a draft"));
    await user.click(panel.getByLabelText("Send the tags"));
    await user.click(panel.getByRole("button", { name: "Save" }));
    await waitFor(async () =>
      expect((await b.getDevtoSettings(site.id)).settings?.collections.posts).toMatchObject({
        post: "explicit",
        publish: true,
        tags: true,
        cover: false,
      }),
    );
    expect((await b.listSites())[0].devtoOn).toBe(true);
  });

  it("posts as the account picked, when the device has two", async () => {
    const b = createFakeBridge({ ...sampleSeed(), devto: acct });
    await b.addDevto("key-worker");
    const site = (await b.listSites())[0];
    renderScreen(
      <OpenWeb
        bridge={b}
        site={site}
        onChanged={() => undefined}
        onOpenServices={() => undefined}
      />,
    );
    const user = userEvent.setup();
    await screen.findByRole("region", { name: "Cross-post" });
    await user.click(screen.getByRole("button", { name: "Set up dev.to" }));
    const panel = within(screen.getByRole("group", { name: "dev.to settings" }));
    await user.selectOptions(panel.getByLabelText("Account"), "@worker");
    await user.type(panel.getByLabelText("Site address"), URL);
    await user.click(panel.getByRole("button", { name: "Save" }));
    await waitFor(async () =>
      expect((await b.getDevtoSettings(site.id)).settings?.account).toBe("worker"),
    );
    expect((await b.getDevtoSettings(site.id)).identity?.username).toBe("worker");
  });
});

describe("DevtoPost", () => {
  const settings: DevtoSettings = {
    url: URL,
    key: "devto",
    collections: {
      posts: { post: "explicit", url: "/posts/{slug}/", publish: false, tags: false, cover: false },
    },
  };
  it("shows the article and its warnings, then posts it", async () => {
    const ref = { collection: "posts", path: "content/posts/x.md" };
    const b = createFakeBridge({
      ...sampleSeed(),
      devto: acct,
      devtoSites: { site1: settings },
      entries: {
        site1: {
          [ref.path]: {
            ref,
            slug: "x",
            fields: { title: "Hello" },
            keys: ["title"],
            body: "Hi\n\n{{< youtube x >}}",
            format: "yaml-frontmatter",
            source: "main",
            base: "rev1",
            readOnly: false,
          },
        },
      },
    });
    const done: string[] = [];
    renderScreen(
      <DevtoPost
        bridge={b}
        siteId="site1"
        entryRef={ref}
        onCancel={() => undefined}
        onDone={(p) => done.push(p.url)}
      />,
    );
    expect(await screen.findByText(/saved as a draft/i)).toBeTruthy();
    expect(
      screen.getByText(/Canonical link: https:\/\/blog\.example\.com\/posts\/x\//),
    ).toBeTruthy();
    expect(
      within(screen.getByRole("group", { name: "Warnings" })).getByText(/youtube/),
    ).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Post" }));
    await waitFor(() => expect(done).toHaveLength(1));
  });

  it("shows why an article can't be previewed", async () => {
    const b = createFakeBridge({ ...sampleSeed(), devto: acct });
    renderScreen(
      <DevtoPost
        bridge={b}
        siteId="site1"
        entryRef={{ collection: "posts", path: "content/posts/x.md" }}
        onCancel={() => undefined}
        onDone={() => undefined}
      />,
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(/not turned on/);
  });
});
