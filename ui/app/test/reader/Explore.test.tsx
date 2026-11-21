import { useState } from "react";
import { describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { ExploreScreen } from "../../src/reader/ExploreScreen";

const seed = (over: Partial<NonNullable<FakeSeed["explore"]>> = {}): FakeSeed => ({
  ...sampleSeed(),
  subscriptions: [{ url: "https://a.example/feed" }],
  feeds: {
    "https://a.example/feed": {
      title: "Light Study",
      items: [{ id: "1", title: "Post", published: "2026-11-19T10:00:00Z" }],
    },
  },
  explore: {
    sources: [
      {
        id: "kagi",
        title: "Small Web",
        group: "Small web",
        description: "Indie blogs",
        feeds: [{ title: "Tiny Blog", url: "https://tiny.example/feed" }],
      },
      {
        id: "photo",
        title: "Photography",
        feeds: [
          {
            title: "Light Study",
            url: "https://a.example/feed",
            siteUrl: "https://a.example",
            category: "Film",
          },
          { title: "Darkroom Notes", url: "https://b.example/rss", category: "Film" },
          { title: "Street Daily", url: "https://c.example/rss", category: "Street" },
        ],
      },
    ],
    ...over,
  },
});

function Harness({ b, start }: { b: ReturnType<typeof createFakeBridge>; start?: string }) {
  const [s, setS] = useState(start);
  return <ExploreScreen bridge={b} source={s} onSource={setS} />;
}
const show = (s = seed(), start?: string) => {
  const b = createFakeBridge(s);
  renderScreen(<Harness b={b} start={start} />);
  return { b, user: userEvent.setup() };
};

describe("Explore", () => {
  it("lists the sources by group and opens the first one", async () => {
    show(seed(), "kagi");
    expect(await screen.findByRole("option", { name: /Small Web/ })).toBeTruthy();
    expect(screen.getByRole("option", { name: /Photography/ })).toBeTruthy();
    expect(await screen.findByText("Tiny Blog")).toBeTruthy();
  });

  it("searches the lists by name or description, and says when none match", async () => {
    const { user } = show(seed(), "kagi");
    const box = await screen.findByLabelText("Search lists");
    await user.type(box, "photo");
    expect(screen.queryByRole("option", { name: /Small Web/ })).toBeNull();
    expect(screen.getByRole("option", { name: /Photography/ })).toBeTruthy();
    await user.clear(box);
    await user.type(box, "indie"); // matches a description
    expect(screen.getByRole("option", { name: /Small Web/ })).toBeTruthy();
    expect(screen.queryByRole("option", { name: /Photography/ })).toBeNull();
    await user.clear(box);
    await user.type(box, "zzz");
    expect(screen.getByText(/No lists match/)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Clear list search" }));
    expect(screen.getAllByRole("option")).toHaveLength(2);
  });

  it("searches, filters by category and marks what is followed", async () => {
    const { user } = show(seed(), "photo");
    const list = await screen.findByRole("list", { name: "feeds" });
    expect(within(list).getAllByRole("listitem")).toHaveLength(3);
    expect(within(list).getByText(/Following/)).toBeTruthy();
    await user.click(screen.getByRole("radio", { name: "Street" }));
    expect(
      within(screen.getByRole("list", { name: "feeds" })).getAllByRole("listitem"),
    ).toHaveLength(1);
    await user.click(screen.getByRole("radio", { name: "All" }));
    await user.type(screen.getByLabelText("Search feeds"), "dark");
    expect(
      within(screen.getByRole("list", { name: "feeds" })).getAllByRole("listitem"),
    ).toHaveLength(1);
    await user.clear(screen.getByLabelText("Search feeds"));
    await user.type(screen.getByLabelText("Search feeds"), "zzz");
    expect(await screen.findByText(/No feeds match/)).toBeTruthy();
  });

  it("follows one feed", async () => {
    const s = seed();
    s.feeds!["https://b.example/rss"] = { title: "Darkroom Notes", items: [] };
    const { b, user } = show(s, "photo");
    await user.click(await screen.findByRole("button", { name: "Follow Darkroom Notes" }));
    await waitFor(async () =>
      expect((await b.listFeedSources()).map((x) => x.url)).toContain("https://b.example/rss"),
    );
    expect(screen.queryByRole("button", { name: "Follow Darkroom Notes" })).toBeNull();
  });

  it("follows a selection into a folder, and a whole category", async () => {
    const { b, user } = show(seed(), "photo");
    await user.click(await screen.findByRole("checkbox", { name: "Select Darkroom Notes" }));
    await user.click(screen.getByRole("checkbox", { name: "Select Street Daily" }));
    await user.type(screen.getByLabelText("Folder"), "Photography");
    await user.click(screen.getByRole("button", { name: "Follow 2 selected" }));
    expect(await screen.findByText(/Following 2 feeds/)).toBeTruthy();
    const subs = await b.listFeedSources();
    expect(subs.filter((x) => x.folder === "Photography")).toHaveLength(2);
    expect(
      screen.getByRole("checkbox", { name: "Select Light Study" }).getAttribute("aria-disabled"),
    ).toBe("true");
  });

  it("follows every feed of a category", async () => {
    const { b, user } = show(seed(), "photo");
    await user.click(await screen.findByRole("radio", { name: "Film" }));
    await user.click(screen.getByRole("button", { name: "Follow all 1 in Film" }));
    await waitFor(async () =>
      expect((await b.listFeedSources()).some((x) => x.folder === "Film")).toBe(true),
    );
  });

  it("on a first visit explains lists and suggests where to start", async () => {
    const s = seed();
    s.subscriptions = [];
    s.explore!.sources!.push({
      id: "topic-programming",
      title: "Programming",
      feeds: [{ title: "Dev Blog", url: "https://dev.example/feed" }],
    });
    const { user } = show(s);
    expect(await screen.findByRole("heading", { name: "Find something to read" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /Open list.*Programming/ }));
    expect(await screen.findByText("Dev Blog")).toBeTruthy();
  });

  it("says when it is showing an older copy", async () => {
    const s = seed();
    s.explore!.sources![1]!.stale = true;
    show(s, "photo");
    expect((await screen.findByRole("status")).textContent).toMatch(/Can't reach the list/);
  });

  it("reports a list that cannot be opened", async () => {
    const b = createFakeBridge(seed());
    b.getExploreSource = async () => {
      throw new Error("api: explore: HTTP 503");
    };
    renderScreen(<Harness b={b} start="photo" />);
    expect((await screen.findByRole("alert")).textContent).toMatch(/503/);
  });
});
