import { describe, expect, it } from "vitest";
import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, FeedStatus, SiteSummary } from "@pressroom/bridge";
import { Feed } from "./Feed";
import { createFakeBridge, sampleSeed } from "../fakeBridge";

const none = { enabled: false, title: false, description: false, limit: false, fullContent: false, collections: false, siteUrl: false };

const hugo: FeedStatus = {
  generator: "hugo", kind: "builtin", how: "Hugo's built-in RSS feed", feedPath: "/index.xml", files: ["hugo.toml"],
  settings: { enabled: true, title: "Blog", description: "", limit: 0, fullContent: false, collections: [], siteUrl: "https://blog.example.com/" },
  can: { ...none, enabled: true, title: true, limit: true },
  fixed: ["Hugo's built-in feed lists the pages of every section, newest first, with their summaries."],
  notes: ["The title is the site's title: changing it changes the whole site's."],
};

const astro: FeedStatus = {
  generator: "astro", kind: "none", how: "Astro has no built-in feed; the app can add one as src/pages/rss.xml.js, with no new dependencies",
  feedPath: "/rss.xml", files: ["src/pages/rss.xml.js"],
  settings: { enabled: false, title: "", description: "", limit: 20, fullContent: false, collections: [{ name: "posts", url: "/posts/{slug}/" }], siteUrl: "" },
  can: { enabled: true, title: true, description: true, limit: true, fullContent: true, collections: true, siteUrl: true },
};

function Harness({ bridge }: { bridge: Bridge }) {
  const [site, setSite] = useState<SiteSummary>();
  if (!site) void bridge.listSites().then((s) => setSite(s[0]));
  return site ? <Feed bridge={bridge} site={site} /> : null;
}

function setup(feed: FeedStatus) {
  const s = sampleSeed();
  s.feeds = { site1: feed };
  const b = createFakeBridge(s);
  render(<Harness bridge={b} />);
  return { b, user: userEvent.setup() };
}

describe("Feed", () => {
  it("edits a built-in feed and shows what is fixed", async () => {
    const { b, user } = setup(hugo);
    expect(await screen.findByText(/The feed is on/)).toBeTruthy();
    expect(screen.getByText(/with their summaries/)).toBeTruthy();
    expect(screen.queryByLabelText(/Full content/)).toBeNull();
    const limit = screen.getByLabelText(/Items in the feed/);
    await user.clear(limit);
    await user.type(limit, "15");
    await user.click(screen.getByRole("button", { name: "Save feed" }));
    expect(await screen.findByRole("status")).toBeTruthy();
    expect((await b.getFeed("site1")).settings.limit).toBe(15);
    await user.click(screen.getByRole("button", { name: "Check live site" }));
    expect((await screen.findByText(/serves the feed/)).textContent).toContain("https://blog.example.com/index.xml");
  });

  it("sets up a feed where there is none", async () => {
    const { b, user } = setup(astro);
    await user.click(await screen.findByRole("button", { name: "Set up a feed" }));
    await user.click(screen.getByRole("button", { name: "Add the feed" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/full URL/);
    await user.type(screen.getByLabelText(/Site address/), "https://astro.example.com");
    const addr = screen.getByLabelText("Entry address for posts");
    await user.clear(addr);
    await user.type(addr, "/blog/{{slug}/");
    await user.click(screen.getByRole("button", { name: "Add the feed" }));
    expect(await screen.findByText(/The feed is on/)).toBeTruthy();
    const f = await b.getFeed("site1");
    expect(f.kind).toBe("app");
    expect(f.settings).toMatchObject({ enabled: true, siteUrl: "https://astro.example.com", collections: [{ name: "posts", url: "/blog/{slug}/" }] });
    expect(f.settings.title).not.toBe("");
  });

  it("leaves a site's own feed alone", async () => {
    setup({ ...astro, kind: "custom", how: "the site's own feed: src/pages/feed.xml.ts", files: ["src/pages/feed.xml.ts"], can: none, settings: { ...astro.settings, enabled: true } });
    expect(await screen.findByText(/has its own feed/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Save feed|Set up a feed/ })).toBeNull();
  });
});
