import { describe, expect, it } from "vitest";
import { useState } from "react";
import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, FeedStatus, SiteSummary } from "@pressroom/bridge";
import { Feed } from "../../src/settings/Feed";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const none = {
  enabled: false,
  title: false,
  description: false,
  limit: false,
  fullContent: false,
  collections: false,
  siteUrl: false,
};

const hugo: FeedStatus = {
  generator: "hugo",
  kind: "builtin",
  how: "Hugo's built-in RSS feed",
  feedPath: "/index.xml",
  files: ["hugo.toml"],
  settings: {
    enabled: true,
    title: "Blog",
    description: "",
    limit: 0,
    fullContent: false,
    collections: [],
    siteUrl: "https://blog.example.com/",
  },
  can: { ...none, enabled: true, title: true, limit: true },
  read: none,
  fixed: [
    "Hugo's built-in feed lists the pages of every section, newest first, with their summaries.",
  ],
  notes: ["The title is the site's title: changing it changes the whole site's."],
};

const astro: FeedStatus = {
  generator: "astro",
  kind: "none",
  how: "Astro has no built-in feed; the app can add one as src/pages/rss.xml.js, with no new dependencies",
  feedPath: "/rss.xml",
  files: ["src/pages/rss.xml.js"],
  settings: {
    enabled: false,
    title: "",
    description: "",
    limit: 20,
    fullContent: false,
    collections: [{ name: "posts", url: "/posts/{slug}/" }],
    siteUrl: "",
  },
  can: {
    enabled: true,
    title: true,
    description: true,
    limit: true,
    fullContent: true,
    collections: true,
    siteUrl: true,
  },
  read: none,
};

function Harness({ bridge }: { bridge: Bridge }) {
  const [site, setSite] = useState<SiteSummary>();
  if (!site) void bridge.listSites().then((s) => setSite(s[0]));
  return site ? <Feed bridge={bridge} site={site} /> : null;
}

function setup(feed: FeedStatus) {
  const s = sampleSeed();
  s.siteFeeds = { site1: feed };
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
    expect((await screen.findByText(/serves the feed/)).textContent).toContain(
      "https://blog.example.com/index.xml",
    );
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
    expect(f.settings).toMatchObject({
      enabled: true,
      siteUrl: "https://astro.example.com",
      collections: [{ name: "posts", url: "/blog/{slug}/" }],
    });
    expect(f.settings.title).not.toBe("");
  });

  it("shows a site's own feed read-only", async () => {
    const { user } = setup({
      ...astro,
      kind: "custom",
      how: "src/pages/rss.xml.ts",
      feedPath: "/rss.xml",
      files: ["src/pages/rss.xml.ts"],
      can: none,
      settings: {
        enabled: true,
        title: "Sid's blog",
        description: "",
        limit: 15,
        fullContent: false,
        collections: [{ name: "blog" }],
        siteUrl: "https://a.example",
      },
      read: { ...none, title: true, limit: true, collections: true, siteUrl: true },
      preview: 'import rss from "@astrojs/rss";',
      previewFile: "src/pages/rss.xml.ts",
    });
    const own = await screen.findByRole("group", { name: "The site's own feed" });
    expect(own.textContent).toContain("Sid's blog");
    expect(own.textContent).toContain("15");
    expect(own.textContent).toContain("blog");
    expect(own.textContent).not.toMatch(/Description/);
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.queryByRole("button", { name: /Save feed|Set up a feed/ })).toBeNull();
    await user.click(screen.getByText("View src/pages/rss.xml.ts"));
    expect(screen.getByText(/@astrojs\/rss/)).toBeTruthy();
    expect(screen.getByRole("dialog", { name: "src/pages/rss.xml.ts" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Close" }));
    await user.click(screen.getByRole("button", { name: "Check live site" }));
    expect(
      (await within(screen.getByRole("region", { name: "Live site" })).findByRole("status"))
        .textContent,
    ).toContain("https://a.example/rss.xml");
  });
});

describe("Feed with a live site address", () => {
  it("offers the live address when the feed has none", async () => {
    const s = sampleSeed();
    s.siteFeeds = { site1: astro };
    const b = createFakeBridge(s);
    await b.setLiveUrl("site1", "https://live.example.com/");
    render(<Harness bridge={b} />);
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "Set up a feed" }));
    await user.click(await screen.findByRole("button", { name: "Use the live address" }));
    expect((screen.getByLabelText(/Site address/) as HTMLInputElement).value).toBe(
      "https://live.example.com/",
    );
  });
});

it("clamps the item limit and persists collection choices and Astro entry addresses", async () => {
  const { b, user } = setup({
    ...astro,
    kind: "app",
    settings: { ...astro.settings, enabled: true, title: "Feed", siteUrl: "https://example.com" },
  });
  const limit = await screen.findByLabelText("Items in the feed");
  await user.clear(limit);
  await user.type(limit, "10001");
  expect((limit as HTMLInputElement).value).toBe("10000");
  await user.clear(limit);
  fireEvent.change(limit, { target: { value: "-1" } });
  expect((limit as HTMLInputElement).value).toBe("0");
  const posts = screen.getByRole("checkbox", { name: "Posts" });
  await user.click(posts);
  expect(screen.queryByLabelText("Entry address for posts")).toBeNull();
  await user.click(posts);
  const address = screen.getByLabelText("Entry address for posts");
  await user.clear(address);
  await user.type(address, "/articles/{{slug}/");
  await user.click(screen.getByRole("button", { name: "Save feed" }));
  expect(await screen.findByRole("status")).toBeTruthy();
  expect((await b.getFeed("site1")).settings).toMatchObject({
    limit: 0,
    collections: [{ name: "posts", url: "/articles/{slug}/" }],
  });
});
