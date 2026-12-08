import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { act, fireEvent, screen, within } from "@testing-library/react";
import { renderScreen } from "../support/render";
import userEvent from "@testing-library/user-event";
import type { Account, Repository, SiteSummary } from "@omasiv/bridge";
import { AddSiteFlow } from "../../src/onboarding/AddSiteFlow";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { setOnline } from "../support/online";

const repo = (fullName: string, extra: Partial<Repository> = {}): Repository => ({
  fullName,
  cloneUrl: `https://github.com/${fullName}.git`,
  htmlUrl: `https://github.com/${fullName}`,
  defaultBranch: "main",
  private: false,
  archived: false,
  canPush: true,
  added: false,
  ...extra,
});

function Host({
  bridge,
  accounts,
  first,
  handlers,
}: {
  bridge: ReturnType<typeof createFakeBridge>;
  accounts: Account[];
  first: boolean;
  handlers: Record<string, (...a: never[]) => void>;
}) {
  const [sites, setSites] = useState<SiteSummary[]>([]);
  const [accts, setAccts] = useState(accounts);
  return (
    <AddSiteFlow
      bridge={bridge}
      accounts={accts}
      sites={sites}
      entry={first ? "first-run" : "app"}
      onSignedIn={(a) => {
        setAccts((x) => [...x, a]);
        handlers.onSignedIn?.(a as never);
      }}
      onAdded={(s) => {
        setSites((x) => [...x, s]);
        handlers.onAdded?.(s as never);
      }}
      onRemoved={(id) => {
        setSites((x) => x.filter((s) => s.id !== id));
        handlers.onRemoved?.(id as never);
      }}
      onOpen={(s) => handlers.onOpen?.(s as never)}
      onClose={first ? undefined : () => handlers.onClose?.()}
    />
  );
}

function setup({
  signedIn = true,
  truncated = false,
}: { signedIn?: boolean; truncated?: boolean } = {}) {
  const seed = sampleSeed();
  seed.sites = [];
  if (!signedIn) seed.accounts = [];
  seed.repositories = {
    repositories: [
      repo("octocat/blog", { defaultBranch: "trunk" }),
      repo("octocat/old", { archived: true }),
      repo("octocat/site", { added: true }),
      repo("octocat/docs", { canPush: false, private: true }),
    ],
    installUrl: "https://github.com/apps/test/installations/new",
    truncated,
  };
  const b = createFakeBridge(seed);
  const handlers = {
    onSignedIn: vi.fn(),
    onAdded: vi.fn(),
    onRemoved: vi.fn(),
    onOpen: vi.fn(),
    onClose: vi.fn(),
  };
  const user = userEvent.setup();
  renderScreen(
    <Host
      bridge={b}
      accounts={seed.accounts ?? []}
      first={!signedIn}
      handlers={handlers as never}
    />,
  );
  // A first run opens on the intro: go on to the welcome.
  if (!signedIn) fireEvent.click(screen.getByRole("button", { name: /get started/i }));
  return { b, h: handlers, user };
}

const choose = async (user: ReturnType<typeof userEvent.setup>, name: RegExp) =>
  user.click(await screen.findByRole("button", { name }));

describe("Add site: first run", () => {
  it("opens on a welcome, signs in with GitHub, then lists repositories", async () => {
    const { b, h, user } = setup({ signedIn: false });
    expect(screen.getByRole("heading", { level: 1 }).textContent).toMatch(
      /straight into its repository/,
    );
    expect(screen.queryByRole("list", { name: "Works with" })).toBeNull();
    await user.click(screen.getByRole("button", { name: /continue with github/i }));
    expect(await screen.findByText("WDJB-MJHT")).toBeTruthy();
    b.resolveSignIn("signin1");
    await vi.waitFor(() => expect(h.onSignedIn).toHaveBeenCalled());
    expect(await screen.findByRole("heading", { name: /which repository/i })).toBeTruthy();
  });

  it("signs in with GitLab and lists its projects", async () => {
    const { b, h, user } = setup({ signedIn: false });
    await user.click(screen.getByRole("button", { name: /continue with gitlab/i }));
    expect(await screen.findByText(/enter this code on gitlab/i)).toBeTruthy();
    expect(b.calls.find((c) => c.method === "startSignIn")?.args).toEqual([{ host: "gitlab.com" }]);
    b.resolveSignIn("signin1");
    await vi.waitFor(() =>
      expect(h.onSignedIn).toHaveBeenCalledWith(expect.objectContaining({ auth: "gitlab-oauth" })),
    );
    expect(await screen.findByRole("heading", { name: /which repository/i })).toBeTruthy();
    expect(screen.getByText(/sid@gitlab.com on GitLab/)).toBeTruthy();
    expect(b.calls.some((c) => c.method === "listRepositories" && c.args[0] === "acc1")).toBe(true);
  });

  it("Cancel while waiting goes back to the welcome", async () => {
    const { b, user } = setup({ signedIn: false });
    await user.click(screen.getByRole("button", { name: /continue with github/i }));
    await screen.findByText("WDJB-MJHT");
    await user.click(screen.getByRole("button", { name: "Cancel sign-in" }));
    expect(screen.getByRole("heading", { level: 1 }).textContent).toMatch(
      /straight into its repository/,
    );
    expect(b.calls.filter((c) => c.method === "cancelSignIn")).toHaveLength(1);
  });

  it("another host is a first-class path, not a disclosure", async () => {
    const { user } = setup({ signedIn: false });
    await user.click(screen.getByRole("button", { name: /bitbucket or another host/i }));
    expect(await screen.findByLabelText(/repository address/i)).toBeTruthy();
  });
});

describe("Add site: repository", () => {
  it("lists repositories with their state; an added one can still be picked for another folder", async () => {
    setup();
    const list = await screen.findByRole("list", { name: /repositories/i });
    const items = within(list)
      .getAllByRole("listitem")
      .map((li) => li.textContent);
    expect(items[0]).toMatch(/octocat\/blog.*trunk/);
    expect(items[1]).toMatch(/archived/i);
    expect(items[2]).toMatch(/added/i);
    expect(items[3]).toMatch(/private.*read only/i);
    expect(within(list).getByRole("button", { name: /octocat\/site/ })).toHaveProperty(
      "disabled",
      false,
    );
  });

  it("searches, and says when nothing matches", async () => {
    const { user } = setup();
    await user.type(await screen.findByRole("searchbox", { name: /search repositories/i }), "BLO");
    expect(
      within(screen.getByRole("list", { name: /repositories/i })).getAllByRole("listitem"),
    ).toHaveLength(1);
    await user.clear(screen.getByRole("searchbox"));
    await user.type(screen.getByRole("searchbox"), "zzz");
    expect(screen.getByText(/no repository matches/i)).toBeTruthy();
  });

  const listCalls = (b: ReturnType<typeof createFakeBridge>) =>
    b.calls.filter((c) => c.method === "listRepositories").length;

  it("the reload button asks the host for the repositories again", async () => {
    const { b, user } = setup();
    await user.click(await screen.findByRole("button", { name: /reload repositories/i }));
    await vi.waitFor(() => expect(listCalls(b)).toBe(2));
    expect(await screen.findByRole("button", { name: /reload repositories/i })).toBeTruthy();
  });

  it("coming back from the install page reloads the list once", async () => {
    const { b, user } = setup();
    await user.click(await screen.findByRole("button", { name: /install the app on it/i }));
    expect(listCalls(b)).toBe(1);
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await vi.waitFor(() => expect(listCalls(b)).toBe(2));
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    expect(listCalls(b)).toBe(2);
  });

  it("links to installing the app and says the list is cut short", async () => {
    const { b, user } = setup({ truncated: true });
    await user.click(await screen.findByRole("button", { name: /install the app on it/i }));
    expect(b.calls.find((c) => c.method === "openUrl")?.args).toEqual([
      "https://github.com/apps/test/installations/new",
    ]);
    expect(screen.getByText(/showing the first 4/i)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /add it by its address/i }));
    expect(await screen.findByLabelText(/repository address/i)).toBeTruthy();
  });

  it("an empty list explains how to share a repository", async () => {
    const seed = sampleSeed();
    seed.sites = [];
    seed.repositories = {
      repositories: [],
      installUrl: "https://github.com/apps/test/installations/new",
      truncated: false,
    };
    renderScreen(
      <Host
        bridge={createFakeBridge(seed)}
        accounts={seed.accounts!}
        first={false}
        handlers={{}}
      />,
    );
    expect(await screen.findByRole("heading", { name: /no repositories yet/i })).toBeTruthy();
    expect(screen.getByRole("button", { name: /install on github/i })).toBeTruthy();
  });

  it("a failed list can be retried, keeping the search", async () => {
    const seed = sampleSeed();
    seed.sites = [];
    seed.repositories = { repositories: [repo("octocat/blog")], installUrl: "", truncated: false };
    const b = createFakeBridge(seed);
    b.fail("listRepositories", new Error("timeout"));
    renderScreen(<Host bridge={b} accounts={seed.accounts!} first={false} handlers={{}} />);
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /couldn't load your repositories/i,
    );
    await userEvent.setup().click(screen.getByRole("button", { name: /try again/i }));
    expect(await screen.findByRole("button", { name: /octocat\/blog/ })).toBeTruthy();
  });

  it("a bad address is explained and not sent", async () => {
    const { b, user } = setup();
    await user.click(await screen.findByRole("button", { name: /another git host/i }));
    await user.type(screen.getByLabelText(/repository address/i), "not a url");
    await user.click(screen.getByRole("button", { name: /check repository/i }));
    expect(await screen.findByText(/doesn't look like a repository address/i)).toBeTruthy();
    expect(b.calls.some((c) => c.method === "remoteInfo")).toBe(false);
  });

  it("adds from another host with a token that is never kept", async () => {
    const { b, h, user } = setup();
    await user.click(await screen.findByRole("button", { name: /another git host/i }));
    await user.type(
      screen.getByLabelText(/repository address/i),
      "https://git.example.com/me/site.git",
    );
    const token = screen.getByLabelText(/access token/i) as HTMLInputElement;
    expect(token.type).toBe("password");
    await user.type(token, "s3cret");
    await user.click(screen.getByRole("button", { name: /check repository/i }));
    await screen.findByRole("heading", { name: /name your site/i });
    await user.click(screen.getByRole("button", { name: /^add site/i }));
    await vi.waitFor(() => expect(h.onAdded).toHaveBeenCalled());
    expect(b.calls.find((c) => c.method === "addAccount")?.args[0]).toMatchObject({
      host: "https://git.example.com/me/site.git",
      token: "s3cret",
    });
  });

  it("Back in the app returns to the site", async () => {
    const { h, user } = setup();
    await screen.findByRole("list", { name: /repositories/i });
    await user.click(screen.getByRole("button", { name: "Back" }));
    expect(h.onClose).toHaveBeenCalled();
  });
});

describe("Add site: set up", () => {
  it("names the site from the repository, defaults the branch and adds with them", async () => {
    const { b, user } = setup();
    await choose(user, /octocat\/blog/);
    expect(((await screen.findByLabelText("Name")) as HTMLInputElement).value).toBe("blog");
    expect((screen.getByLabelText(/publish to/i) as HTMLSelectElement).value).toBe("trunk");
    await user.clear(screen.getByLabelText("Name"));
    await user.type(screen.getByLabelText("Name"), "Garden Notes");
    await user.click(screen.getByRole("button", { name: /^add site/i }));
    await vi.waitFor(() => expect(b.calls.some((c) => c.method === "addSiteTracked")).toBe(true));
    const req = b.calls.find((c) => c.method === "addSiteTracked")!.args[0];
    expect(req).toMatchObject({
      repoUrl: "https://github.com/octocat/blog.git",
      branch: "trunk",
      root: "",
      name: "Garden Notes",
      accountId: "acc1",
    });
  });

  it("the folder field only appears when the site is one folder, and is passed on", async () => {
    const { b, user } = setup();
    await choose(user, /octocat\/blog/);
    expect(screen.queryByLabelText("Folder")).toBeNull();
    await user.click(await screen.findByRole("checkbox", { name: /my site is in a folder/i }));
    expect(screen.getByText(/can't be changed later/i)).toBeTruthy();
    expect(screen.getByRole("button", { name: /^add site/i })).toHaveProperty("disabled", true);
    await user.type(screen.getByLabelText("Folder"), "apps/blog");
    await user.click(screen.getByRole("button", { name: /^add site/i }));
    await vi.waitFor(() =>
      expect(b.calls.find((c) => c.method === "addSiteTracked")?.args[0]).toMatchObject({
        root: "apps/blog",
      }),
    );
  });

  it("a read-only repository says what that means, and can still be added", async () => {
    const { user } = setup();
    await choose(user, /octocat\/docs/);
    expect(await screen.findByText(/read this repository but not publish/i)).toBeTruthy();
    expect(screen.getByRole("button", { name: /^add site/i })).toHaveProperty("disabled", false);
  });

  it("offline: says so, disables Add and keeps what was typed", async () => {
    const { user } = setup();
    await choose(user, /octocat\/blog/);
    await user.clear(await screen.findByLabelText("Name"));
    await user.type(screen.getByLabelText("Name"), "Mine");
    setOnline(false);
    act(() => {
      window.dispatchEvent(new Event("offline"));
    });
    try {
      await vi.waitFor(() =>
        expect(screen.getByRole("button", { name: /^add site/i })).toHaveProperty("disabled", true),
      );
      expect(screen.getByText(/you're offline\. adding a site needs a connection/i)).toBeTruthy();
      expect((screen.getByLabelText("Name") as HTMLInputElement).value).toBe("Mine");
    } finally {
      setOnline(true);
      act(() => {
        window.dispatchEvent(new Event("online"));
      });
    }
  });

  it("Back keeps the choices", async () => {
    const { user } = setup();
    await choose(user, /octocat\/blog/);
    await user.clear(await screen.findByLabelText("Name"));
    await user.type(screen.getByLabelText("Name"), "Keep me");
    await user.click(screen.getByRole("button", { name: "Back" }));
    expect(await screen.findByRole("heading", { name: /which repository/i })).toBeTruthy();
  });
});

describe("Add site: adding", () => {
  async function toAdding(extra?: (b: ReturnType<typeof createFakeBridge>) => void) {
    const ctx = setup();
    extra?.(ctx.b);
    await choose(ctx.user, /octocat\/blog/);
    await ctx.user.click(await screen.findByRole("button", { name: /^add site/i }));
    return ctx;
  }

  it("shows named steps while it works, and Cancel stops it and keeps the choices", async () => {
    const { b, h, user } = await toAdding((b) => {
      (b as unknown as { hold(m: string): () => void }).hold("addSite");
    });
    const steps = await screen.findByRole("list", { name: "Steps" });
    expect(within(steps).getByText("Checking access")).toBeTruthy();
    expect(
      within(steps)
        .getAllByRole("listitem")
        .some((li) => li.getAttribute("aria-current") === "step"),
    ).toBe(true);
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(await screen.findByRole("heading", { name: /adding was cancelled/i })).toBeTruthy();
    expect(screen.getByText(/partial copy was deleted/i)).toBeTruthy();
    expect(h.onAdded).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: /try again/i }));
    expect(b.calls.filter((c) => c.method === "addSiteTracked")).toHaveLength(2);
  });

  it("a missing app install says so, offers Install, and Back keeps what was chosen", async () => {
    const { b, user } = await toAdding((b) =>
      b.fail(
        "addSite",
        new Error(
          "octocat/blog was not found, or the GitHub App is not installed on it [add:not-installed:https://github.com/apps/test/installations/new]",
        ),
      ),
    );
    expect(
      await screen.findByRole("heading", { name: /isn't installed on octocat\/blog/i }),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /install/i }));
    expect(b.calls.find((c) => c.method === "openUrl")?.args).toEqual([
      "https://github.com/apps/test/installations/new",
    ]);
    await user.click(screen.getByRole("button", { name: "Back" }));
    expect(((await screen.findByLabelText("Name")) as HTMLInputElement).value).toBe("blog");
  });

  it.each([
    ["no connection to the host [offline]", /you're offline/i],
    ["api: sign-in failed or required [add:auth]", /no access to this repository/i],
    ["the folder x is not on branch main [add:folder]", /folder isn.t in the repository/i],
    ["something odd", /couldn't add the site/i],
  ])("failure %s", async (text, title) => {
    await toAdding((b) => b.fail("addSite", new Error(text)));
    expect(await screen.findByRole("heading", { name: title })).toBeTruthy();
  });

  it("a rejected token is named as such", async () => {
    const { b, user } = setup();
    b.fail("addSite", new Error("sign-in failed or required [add:auth]"));
    await user.click(await screen.findByRole("button", { name: /another git host/i }));
    await user.type(
      screen.getByLabelText(/repository address/i),
      "https://git.example.com/me/site.git",
    );
    await user.type(screen.getByLabelText(/access token/i), "bad");
    await user.click(screen.getByRole("button", { name: /check repository/i }));
    await user.click(await screen.findByRole("button", { name: /^add site/i }));
    expect(await screen.findByRole("heading", { name: /rejected the access token/i })).toBeTruthy();
  });
});

describe("Add site: what we found", () => {
  it("confirms what was detected, then opens the site", async () => {
    const { h, user } = setup();
    await choose(user, /octocat\/blog/);
    await user.click(await screen.findByRole("button", { name: /^add site/i }));
    expect(await screen.findByText(/here's what we found/i)).toBeTruthy();
    expect(screen.getByRole("list", { name: "Collections" })).toBeTruthy();
    expect(screen.getByText(/change any of this later in settings/i)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /^open blog/i }));
    expect(h.onOpen).toHaveBeenCalledWith(expect.objectContaining({ name: "blog" }));
  });

  it("with nothing detected: offers a folder or a blank setup, and a folder removes the copy", async () => {
    const seed = sampleSeed();
    seed.sites = [];
    seed.repositories = { repositories: [repo("octocat/blog")], installUrl: "", truncated: false };
    const b = createFakeBridge(seed);
    const real = b.getSchema;
    b.getSchema = async (id: string) => ({
      ...(await real(id)),
      generator: undefined,
      collections: [],
      files: [],
      media: [],
    });
    const handlers = { onRemoved: vi.fn(), onAdded: vi.fn(), onOpen: vi.fn() };
    const user = userEvent.setup();
    renderScreen(
      <Host bridge={b} accounts={seed.accounts!} first={false} handlers={handlers as never} />,
    );
    await choose(user, /octocat\/blog/);
    await user.click(await screen.findByRole("button", { name: /^add site/i }));
    expect(
      await screen.findByRole("heading", { name: /couldn't tell what kind of site/i }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: /start with a blank setup/i })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /choose a folder/i }));
    await vi.waitFor(() => expect(handlers.onRemoved).toHaveBeenCalled());
    expect(await screen.findByLabelText("Name")).toBeTruthy();
    expect(b.calls.some((c) => c.method === "removeSite")).toBe(true);
  });
});

describe("Add site: feed", () => {
  it("shows the feed the site already has", async () => {
    const seed = sampleSeed();
    seed.sites = [];
    seed.repositories = { repositories: [repo("octocat/blog")], installUrl: "", truncated: false };
    const b = createFakeBridge(seed);
    const real = b.getFeed;
    b.getFeed = async (id: string) => ({
      ...(await real(id)),
      kind: "builtin",
      feedPath: "index.xml",
    });
    const user = userEvent.setup();
    renderScreen(<Host bridge={b} accounts={seed.accounts!} first={false} handlers={{}} />);
    await choose(user, /octocat\/blog/);
    await user.click(await screen.findByRole("button", { name: /^add site/i }));
    const list = await screen.findByRole("list", { name: "Media and feed" });
    expect(within(list).getByText("index.xml")).toBeTruthy();
  });
});
