import { afterEach, describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { FeedStatus, SiteSummary } from "@pressroom/bridge";
import { Collections } from "../../src/settings/Collections";
import { Feed } from "../../src/settings/Feed";
import { Seo } from "../../src/settings/Seo";
import { SiteAtproto } from "../../src/settings/SiteAtproto";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { setOnline } from "../support/online";
import { renderScreen } from "../support/render";

afterEach(() => setOnline(true));

const siteOf = async (b: ReturnType<typeof createFakeBridge>): Promise<SiteSummary> =>
  (await b.listSites())[0];
const feed: FeedStatus = {
  generator: "hugo",
  kind: "builtin",
  how: "Hugo makes the feed",
  feedPath: "/index.xml",
  files: ["hugo.toml"],
  key: "k",
  settings: {
    enabled: true,
    title: "T",
    description: "",
    siteUrl: "https://x.test",
    limit: 20,
    full: false,
  },
  can: {
    enable: true,
    disable: true,
    title: true,
    description: true,
    siteUrl: true,
    limit: true,
    full: true,
  },
} as unknown as FeedStatus;

describe("settings that write to the published site need a connection", () => {
  it("Collections: Save is off and says why", async () => {
    setOnline(false);
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    renderScreen(<Collections bridge={b} site={await siteOf(b)} onChanged={() => {}} />);
    await screen.findByRole("button", { name: /^edit posts/i });
    expect(screen.getByRole("note").textContent).toBe(
      "You're offline. Saving the collections needs a connection.",
    );
    await user.click(screen.getByRole("button", { name: /^edit posts/i }));
    await user.click(screen.getAllByRole("button", { name: "Add field" })[0]);
    expect(screen.getByRole("button", { name: "Save collections" })).toHaveProperty(
      "disabled",
      true,
    ); // changed, but offline
  });

  it("Collections: opened from Health, the collection's editor is open with its page address focused", async () => {
    const b = createFakeBridge(sampleSeed());
    renderScreen(
      <Collections bridge={b} site={await siteOf(b)} openCollection="posts" onChanged={() => {}} />,
    );
    const dialog = await screen.findByRole("dialog");
    expect(dialog.textContent).toMatch(/Edit/);
    expect(document.activeElement).toBe(screen.getByLabelText(/^page address/i));
  });

  it("Collections: online, the same change can be saved", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    renderScreen(<Collections bridge={b} site={await siteOf(b)} onChanged={() => {}} />);
    await user.click(await screen.findByRole("button", { name: /^edit posts/i }));
    await user.click(screen.getAllByRole("button", { name: "Add field" })[0]);
    expect(screen.queryByRole("note")).toBeNull();
    expect(screen.getByRole("button", { name: "Save collections" })).toHaveProperty(
      "disabled",
      false,
    );
  });

  it("Feed: Save and Check live site are off and say why", async () => {
    setOnline(false);
    const b = createFakeBridge({ ...sampleSeed(), siteFeeds: { site1: feed } });
    renderScreen(<Feed bridge={b} site={await siteOf(b)} />);
    await screen.findByLabelText("Title");
    expect(screen.getByRole("note").textContent).toBe(
      "You're offline. Saving the feed and checking the live site needs a connection.",
    );
    expect(screen.getByRole("button", { name: "Check live site" })).toHaveProperty(
      "disabled",
      true,
    );
    expect(screen.getByRole("button", { name: "Save feed" })).toHaveProperty("disabled", true);
  });

  it("SEO: the buttons that write are off and say why", async () => {
    setOnline(false);
    const b = createFakeBridge(sampleSeed());
    renderScreen(<Seo bridge={b} site={await siteOf(b)} />);
    const add = await screen.findByRole("button", { name: "Add robots.txt" });
    expect(add).toHaveProperty("disabled", true);
    expect(screen.getByRole("note").textContent).toBe(
      "You're offline. Changing the SEO setup needs a connection.",
    );
  });

  it("Atproto: turning it on is off and says why", async () => {
    setOnline(false);
    const seed = sampleSeed();
    seed.atproto = [
      {
        id: "at1",
        handle: "alice.bsky.social",
        did: "did:plc:alice",
        pds: "https://bsky.social",
        createdAt: "2026-11-17T00:00:00Z",
      },
    ];
    const b = createFakeBridge(seed);
    renderScreen(<SiteAtproto bridge={b} site={await siteOf(b)} onChanged={() => {}} />);
    expect((await screen.findByRole("note")).textContent).toBe(
      "You're offline. Changing the atproto settings needs a connection.",
    );
    expect(screen.getByRole("switch", { name: "Publish to atproto" })).toHaveProperty(
      "disabled",
      true,
    );
  });

  it("an offline failure that slipped through reads as a connection problem", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("saveCollections", new Error("api: save collections: dial tcp: no such host [offline]"));
    const user = userEvent.setup();
    renderScreen(<Collections bridge={b} site={await siteOf(b)} onChanged={() => {}} />);
    await user.click(await screen.findByRole("button", { name: /^edit posts/i }));
    await user.click(screen.getAllByRole("button", { name: "Add field" })[0]);
    await user.click(screen.getByRole("button", { name: "Save collections" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "You're offline. Saving the collections needs a connection.",
    );
  });
});
