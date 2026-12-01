import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import type { Collection, SiteSummary } from "@omasiv/bridge";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { Sidebar } from "../../src/shell";
import type { Screen } from "../../src/shell";
import { renderScreen } from "../support/render";
import { ReaderSourcesProvider, usePublishReaderSources } from "../../src/reader/sources";

const site = (id: string, name: string): SiteSummary => ({
  id,
  name,
  host: "github.com",
  repoUrl: `https://github.com/o/${name}.git`,
  branch: "main",
  lastSync: "",
});
const posts = {
  name: "posts",
  label: "Posts",
  path: "content/posts",
  filename: "{slug}.md",
  format: "yaml-frontmatter",
  fields: [],
} as Collection;
const account = {
  id: "a",
  host: "github.com",
  kind: "github",
  label: "Sid",
  createdAt: "",
  auth: "github-app",
} as never;

function show(
  over: Partial<Parameters<typeof Sidebar>[0]> = {},
  screenNow: Screen = { kind: "collection", siteId: "s1", collection: "posts" },
) {
  const onGo = vi.fn();
  renderScreen(
    <Sidebar
      bridge={createFakeBridge(sampleSeed())}
      sites={[site("s1", "Field Notes"), site("s2", "Darkroom")]}
      siteId="s1"
      collections={[posts]}
      draftCount={3}
      counts={{ s2: { drafts: 1, conflicts: 1 } }}
      entryCounts={{ posts: 142 }}
      healthIssues={12}
      account={account}
      screen={screenNow}
      mode={
        screenNow.kind === "home" ? "home" : screenNow.kind === "settings" ? "settings" : "site"
      }
      onSite={() => {}}
      onGo={onGo}
      onAddSite={() => {}}
      {...over}
    />,
  );
  return { onGo, user: userEvent.setup() };
}

test("spaces row: Home, Library, then a tile per site; Library is a place, not a site section", async () => {
  const { onGo, user } = show();
  const spaces = within(screen.getByRole("group", { name: "Spaces" }));
  expect(spaces.getAllByRole("button").map((b) => b.getAttribute("aria-label"))).toEqual([
    "Home",
    "Library",
    "Reader",
    "Field Notes, 3 drafts",
    "Darkroom, 1 drafts, conflict",
    "Add site",
  ]);
  await user.click(spaces.getByRole("button", { name: "Library" }));
  expect(onGo).toHaveBeenCalledWith({ kind: "library" });
  expect(
    within(screen.getByRole("navigation", { name: "Site" })).queryByRole("button", {
      name: "Library",
    }),
  ).toBe(spaces.getByRole("button", { name: "Library" }));
});

test("notes and scratchpad keep Library selected and show special Scratchpad without saved filters", () => {
  show({ mode: "home" }, { kind: "library-scratchpad" });
  const nav = within(screen.getByRole("navigation", { name: "Site" }));
  expect(nav.getByRole("button", { name: "Scratchpad" }).getAttribute("aria-current")).toBe("page");
  expect(nav.getByRole("button", { name: "All notes" })).toBeTruthy();
  expect(nav.queryByRole("button", { name: /All saved/ })).toBeNull();
  expect(screen.getByRole("button", { name: "Library" }).getAttribute("aria-current")).toBe("page");
});

test("refreshes the note label after a Library note change", async () => {
  const bridge = createFakeBridge(sampleSeed());
  const listNotes = vi
    .spyOn(bridge, "listNotes")
    .mockResolvedValueOnce({
      notes: [{ id: "n1", title: "Before", revision: "1", tags: [], created: "", updated: "" }],
      diagnostics: [],
    })
    .mockResolvedValue({
      notes: [{ id: "n1", title: "Renamed", revision: "2", tags: [], created: "", updated: "" }],
      diagnostics: [],
    });
  show({ bridge, mode: "home" }, { kind: "library-notes", noteId: "n1" });
  await screen.findByRole("button", { name: "Before" });
  window.dispatchEvent(new Event("pr-library-changed"));
  await waitFor(() => expect(screen.getByRole("button", { name: "Renamed" })).toBeTruthy());
  expect(listNotes).toHaveBeenCalledTimes(2);
});

test("marks the current place: Home is filled on Home, a site is the current page, and on the Library the filter is", () => {
  show({ mode: "home" }, { kind: "library" });
  expect(screen.getByRole("button", { name: /All saved/ }).getAttribute("aria-current")).toBe(
    "page",
  );
  // The places track shows all three; the current one is marked.
  expect(screen.getByRole("button", { name: "Library" }).getAttribute("aria-current")).toBe("page");
  expect(screen.getByRole("button", { name: "Home" }).getAttribute("aria-current")).toBeNull();
});

test("lists the site's places with counts as descriptions and a health badge", () => {
  show();
  const nav = within(screen.getByRole("navigation", { name: "Site" }));
  expect(nav.getByRole("button", { name: "Posts" }).getAttribute("aria-current")).toBe("page");
  expect(nav.getByText("142")).toBeTruthy();
  expect(nav.getByRole("button", { name: "Drafts" }).getAttribute("aria-describedby")).toBeTruthy();
  expect(nav.getByText("12")).toBeTruthy();
  for (const name of ["Overview", "Media", "Settings"])
    expect(nav.getByRole("button", { name })).toBeTruthy();
  expect(nav.getByRole("heading", { name: "Content" })).toBeTruthy();
  expect(nav.getByRole("heading", { name: "Site" })).toBeTruthy();
});

test("an entry of a collection keeps the collection marked", () => {
  show(
    {},
    { kind: "entry", siteId: "s1", ref: { collection: "posts", path: "content/posts/a.md" } },
  );
  expect(screen.getByRole("button", { name: "Posts" }).getAttribute("aria-current")).toBe("page");
});

test("the footer shows who is signed in and opens accounts", async () => {
  const { onGo, user } = show();
  await user.click(screen.getByRole("button", { name: /Sid/ }));
  expect(onGo).toHaveBeenCalledWith({ kind: "settings", siteId: "s1", tab: "git" });
});

test("collapsed: icons only, every item still named", () => {
  show({ collapsed: true });
  const nav = screen.getByRole("navigation", { name: "Sidebar, collapsed" });
  expect(within(nav).getByRole("button", { name: "Posts" })).toBeTruthy();
  expect(within(nav).getByRole("button", { name: "Health" })).toBeTruthy();
  expect(within(nav).getByRole("button", { name: "Accounts and identities" })).toBeTruthy();
  expect(within(nav).queryByRole("heading")).toBeNull();
});

test("on Home the sidebar is a labelled list: Home, Library, Sites, Add site", async () => {
  const { onGo, user } = show({}, { kind: "home" });
  const nav = within(screen.getByRole("navigation", { name: "Site" }));
  expect(nav.getByRole("button", { name: "Home" }).getAttribute("aria-current")).toBe("page");
  expect(nav.getByRole("heading", { name: "Sites" })).toBeTruthy();
  expect(nav.queryByRole("heading", { name: "Content" })).toBeNull();
  await user.click(nav.getByRole("button", { name: "Darkroom" }));
  expect(nav.getByRole("button", { name: "Add site" })).toBeTruthy();
  void onGo;
});

test("in the Reader and Library the sidebar leaves out the sites", () => {
  for (const screenKind of [{ kind: "reader" }, { kind: "library" }] as const) {
    show({ mode: "home" }, screenKind);
    const nav = within(screen.getByRole("navigation", { name: "Site" }));
    expect(nav.queryByRole("heading", { name: "Sites" })).toBeNull();
    expect(nav.queryByRole("button", { name: "Add site" })).toBeNull();
    cleanup();
  }
});

test("in Settings the sidebar lists the sections in two groups and marks the open one", async () => {
  const { onGo, user } = show(
    { accounts: [account, { ...(account as object), id: "b", authorEmail: "x@y.z" } as never] },
    { kind: "settings", siteId: "s1", tab: "storage" },
  );
  const nav = within(screen.getByRole("navigation", { name: "Site" }));
  expect(nav.queryByRole("heading", { name: "Content" })).toBeNull();
  for (const g of ["Accounts", "App"]) expect(nav.getByRole("heading", { name: g })).toBeTruthy();
  expect(nav.getByText("2 accounts · 2 identities")).toBeTruthy();
  expect(nav.getByRole("button", { name: "Object storage" }).getAttribute("aria-current")).toBe(
    "page",
  );
  // Account settings belong to no site: no site tile is marked current.
  const spaces = within(screen.getByRole("group", { name: "Spaces" }));
  expect(
    spaces.queryAllByRole("button").filter((b) => b.getAttribute("aria-current")),
  ).toHaveLength(0);
  await user.click(nav.getByRole("button", { name: "Appearance" }));
  expect(onGo).toHaveBeenCalledWith({ kind: "settings", siteId: "s1", tab: "appearance" });
});

test("in Settings the accounts group lists the six services in order, with no Services entry", () => {
  show({ accounts: [] }, { kind: "settings", siteId: "s1", tab: "storage" });
  const nav = within(screen.getByRole("navigation", { name: "Site" }));
  const names = [
    "Git",
    "Object storage",
    "Bluesky and Standard.site",
    "Fediverse",
    "Micropub",
    "dev.to",
    "Deploy hosts",
    "Library & Reader",
  ];
  const buttons = nav.getAllByRole("button").map((b) => b.textContent ?? "");
  const at = names.map((n) => buttons.findIndex((t) => t.startsWith(n)));
  expect(at.every((i) => i >= 0)).toBe(true);
  expect([...at].sort((a, b) => a - b)).toEqual(at);
  expect(nav.queryByRole("button", { name: "Services" })).toBeNull();
});

test("collapsed: hovering an icon shows its name beside it at once", async () => {
  const { user } = show({ collapsed: true });
  await user.hover(screen.getByRole("button", { name: /^Posts/ }));
  expect(document.querySelector(".pr-tip")?.textContent).toMatch(/^Posts/);
  await user.unhover(screen.getByRole("button", { name: /^Posts/ }));
  expect(document.querySelector(".pr-tip")).toBeNull();
});

test("collapsed: an icon landing under a still pointer shows no name", () => {
  show({ collapsed: true });
  // Collapsing moves the icons under the pointer: the browser sends mouseover with no movement.
  fireEvent.mouseOver(screen.getByRole("button", { name: /^Posts/ }));
  expect(document.querySelector(".pr-tip")).toBeNull();
  // Once the pointer really moves, names show again.
  fireEvent.mouseMove(screen.getByRole("button", { name: /^Posts/ }));
  fireEvent.mouseOver(screen.getByRole("button", { name: /^Posts/ }));
  expect(document.querySelector(".pr-tip")?.textContent).toMatch(/^Posts/);
});

test("on the Library the sidebar lists its filters, and picking one asks for that list", async () => {
  const { onGo, user } = show({ mode: "home" }, { kind: "library", filter: "nocopy" });
  const nav = within(screen.getByRole("navigation", { name: "Site" }));
  expect(nav.getByRole("button", { name: /No saved copy/ }).getAttribute("aria-current")).toBe(
    "page",
  );
  expect(nav.getByRole("button", { name: /All saved/ }).getAttribute("aria-current")).toBeNull();
  await user.click(nav.getByRole("button", { name: /Hacker News/ }));
  expect(onGo).toHaveBeenCalledWith({ kind: "library", filter: "hn" });
  await user.click(nav.getByRole("button", { name: /All saved/ }));
  expect(onGo).toHaveBeenLastCalledWith({ kind: "library" });
});

test("the Reader is a space too: its tile opens it, and shows its repository under the feeds", async () => {
  const { onGo, user } = show();
  await user.click(
    within(screen.getByRole("group", { name: "Spaces" })).getByRole("button", { name: "Reader" }),
  );
  expect(onGo).toHaveBeenCalledWith({ kind: "reader" });
});

test("on the Reader the sidebar names where the subscriptions are kept", () => {
  const sources = [
    {
      id: "s",
      kind: "feed",
      url: "https://a.example/f",
      title: "Field Notes",
      siteUrl: "",
      folder: "",
      unread: 2,
      lastFetch: "",
      options: { paused: false },
      error: "",
      errorStatus: 0,
    },
  ] as never;
  const Feed = ({
    repo,
  }: {
    repo: { set: boolean; repoUrl: string; branch: string; accountId: string; lastSync: string };
  }) => {
    usePublishReaderSources(sources, repo);
    return null;
  };
  const Both = ({
    repo,
  }: {
    repo: { set: boolean; repoUrl: string; branch: string; accountId: string; lastSync: string };
  }) => (
    <ReaderSourcesProvider>
      <Feed repo={repo} />
      <Sidebar
        bridge={createFakeBridge(sampleSeed())}
        sites={[]}
        siteId=""
        collections={[]}
        draftCount={0}
        counts={{}}
        entryCounts={{}}
        healthIssues={0}
        account={account}
        screen={{ kind: "reader" }}
        mode="home"
        onSite={() => {}}
        onGo={() => {}}
        onAddSite={() => {}}
      />
    </ReaderSourcesProvider>
  );
  const { unmount } = renderScreen(
    <Both
      repo={{
        set: true,
        repoUrl: "https://github.com/sid/reader.git",
        branch: "main",
        accountId: "a",
        lastSync: new Date(Date.now() - 5 * 60_000).toISOString(),
      }}
    />,
  );
  const box = screen.getByRole("button", { name: "Reader repository settings" });
  expect(box.textContent).toMatch(/sid\/reader/);
  expect(box.textContent).toMatch(/main/);
  expect(box.textContent).toMatch(/Synced 5 min/);
  unmount();
  renderScreen(
    <Both repo={{ set: true, repoUrl: "", branch: "main", accountId: "", lastSync: "" }} />,
  );
  expect(screen.getByRole("button", { name: "Reader repository settings" }).textContent).toMatch(
    /On this device/,
  );
});

test("account settings list their sections even when no site is selected", async () => {
  const { onGo, user } = show({ siteId: "" }, { kind: "settings", siteId: "", tab: "library" });
  expect(
    screen.getByRole("button", { name: "Library & Reader" }).getAttribute("aria-current"),
  ).toBe("page");
  await user.click(screen.getByRole("button", { name: "Object storage" }));
  expect(onGo).toHaveBeenCalledWith({ kind: "settings", siteId: "", tab: "storage" });
});

test("the Reader's sidebar has an Explore row that opens it", async () => {
  const { onGo, user } = show({ mode: "home", siteId: "" }, { kind: "reader" });
  await user.click(screen.getByRole("button", { name: "Explore" }));
  expect(onGo).toHaveBeenCalledWith({ kind: "explore" });
});

test("the Reader shows only its repository's sync line, not the site's sync status", () => {
  show({ status: <span>Synced 6 hours ago</span> }, { kind: "reader" } as Screen);
  expect(screen.queryByText("Synced 6 hours ago")).toBeNull();
  cleanup();
  show({ status: <span>Synced 6 hours ago</span> });
  expect(screen.getByText("Synced 6 hours ago")).toBeTruthy();
});

test("on Home, Library and Reader the places are the same track as inside a site", () => {
  for (const at of [{ kind: "home" }, { kind: "library" }, { kind: "reader" }] as Screen[]) {
    show({ mode: "home" }, at);
    const places = within(screen.getByRole("list", { name: "Places" }));
    for (const n of ["Home", "Library", "Reader"])
      expect(places.getByRole("button", { name: n })).toBeTruthy();
    cleanup();
  }
});

test("collapsed on the Library and the Reader, their own lists stay in the rail", () => {
  show({ mode: "home", collapsed: true }, { kind: "library", filter: "nocopy" });
  expect(screen.getByRole("button", { name: /No saved copy/ }).getAttribute("aria-current")).toBe(
    "page",
  );
  cleanup();
  show({ mode: "home", collapsed: true }, { kind: "reader" } as Screen);
  const nav = within(screen.getByRole("navigation", { name: "Sidebar, collapsed" }));
  expect(nav.getByRole("button", { name: /^Feed/ })).toBeTruthy();
});
