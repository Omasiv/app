import { describe, expect, it } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { MicropubIdentity } from "@omasiv/bridge";
import { MicropubIdentities } from "../../src/settings/MicropubIdentities";
import { OpenWeb } from "../../src/settings/OpenWeb";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const ENDPOINT = "https://micro.example.com/micropub";
const acct: MicropubIdentity = {
  id: "mp1",
  endpoint: ENDPOINT,
  label: "micro.example.com",
  createdAt: "2026-11-22T00:00:00Z",
};

describe("MicropubIdentities", () => {
  it("adds an account from an endpoint and a token", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    render(<MicropubIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText("Micropub endpoint"), ENDPOINT);
    await user.type(screen.getByLabelText("Access token"), "secret");
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Add account" }),
    );
    expect(await screen.findByText("micro.example.com")).toBeTruthy();
    expect((await b.listMicropub())[0].endpoint).toBe(ENDPOINT);
  });

  it("shows why the server refused a token", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    render(<MicropubIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText("Micropub endpoint"), ENDPOINT);
    await user.type(screen.getByLabelText("Access token"), "wrong");
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Add account" }),
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(/refused/);
    expect(await b.listMicropub()).toEqual([]);
  });

  it("removes an account after asking", async () => {
    const b = createFakeBridge({ ...sampleSeed(), micropub: [acct] });
    const user = userEvent.setup();
    render(<MicropubIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Remove micro.example.com" }));
    const strip = within(screen.getByRole("group", { name: "Remove micro.example.com" }));
    await user.click(strip.getByRole("button", { name: "Remove" }));
    await waitFor(() => expect(screen.queryByText("micro.example.com")).toBeNull());
    expect(await b.listMicropub()).toEqual([]);
  });
});

describe("Open web: Micropub", () => {
  it("turns Micropub on with title and tags, and shows a preview with no limit", async () => {
    const b = createFakeBridge({ ...sampleSeed(), micropub: [acct] });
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
    await user.click(screen.getByRole("button", { name: "Set up Micropub" }));
    const panel = within(screen.getByRole("group", { name: "Micropub settings" }));
    await user.type(panel.getByLabelText("Site address"), "https://blog.example.com");
    await user.click(
      within(panel.getByRole("radiogroup", { name: "Cross-post mode for posts" })).getByRole(
        "radio",
        { name: "Ask me" },
      ),
    );
    await user.click(panel.getByLabelText("Send the title as the post's name"));
    await user.click(panel.getByLabelText("Send the tags as categories"));
    expect((await screen.findByRole("status")).textContent).toMatch(/\d+ characters/);
    await user.click(panel.getByRole("button", { name: "Save" }));
    await waitFor(async () =>
      expect((await b.getMicropubSettings(site.id)).settings?.collections.posts).toMatchObject({
        post: "explicit",
        title: true,
        tags: true,
      }),
    );
    expect((await b.listSites())[0].micropubEndpoint).toBe(ENDPOINT);
  });
});
