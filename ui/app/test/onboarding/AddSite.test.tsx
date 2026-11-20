import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Repository } from "@pressroom/bridge";
import { AddSite } from "../../src/onboarding/AddSite";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { setOnline } from "../support/online";

const repo = (fullName: string, extra: Partial<Repository> = {}): Repository => ({
  fullName, cloneUrl: `https://github.com/${fullName}.git`, htmlUrl: `https://github.com/${fullName}`,
  defaultBranch: "main", private: false, archived: false, canPush: true, added: false, ...extra,
});

function setup(truncated = false) {
  const seed = sampleSeed();
  seed.sites = [];
  seed.repositories = {
    repositories: [repo("octocat/blog", { defaultBranch: "trunk" }), repo("octocat/old", { archived: true }), repo("octocat/site", { added: true }), repo("octocat/docs", { canPush: false })],
    installUrl: "https://github.com/apps/test/installations/new", truncated,
  };
  const b = createFakeBridge(seed);
  const onAdded = vi.fn();
  const user = userEvent.setup();
  render(<AddSite bridge={b} accounts={seed.accounts!} onAdded={onAdded} onSignIn={() => {}} />);
  return { b, onAdded, user };
}

describe("AddSite offline", () => {
  it("adding a site needs a connection, and says so", async () => {
    setOnline(false);
    try {
      const { user } = setup();
      await user.click(await screen.findByRole("button", { name: /octocat\/blog/ }));
      expect(screen.getByRole("button", { name: "Add site" })).toHaveProperty("disabled", true);
      expect(screen.getByRole("note").textContent).toBe("You're offline. Adding a site needs a connection.");
    } finally {
      setOnline(true);
    }
  });
});

describe("AddSite progress", () => {
  it("shows the step while the repository is cloned, and Cancel stops it", async () => {
    const { b, onAdded, user } = setup();
    const release = b.hold("addSite");
    await user.click(await screen.findByRole("button", { name: /octocat\/blog/ }));
    await user.click(await screen.findByRole("button", { name: /^add site$/i }));
    const ring = await screen.findByRole("status");
    expect(ring.textContent).toMatch(/Cloning repository.*step 2 of 4/);
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    await vi.waitFor(() => expect(screen.getByRole("button", { name: /^add site$/i })).toHaveProperty("disabled", false));
    expect(screen.queryByRole("alert")).toBeNull();
    expect(onAdded).not.toHaveBeenCalled();
    release();
  });
});

describe("AddSite", () => {
  it("lists repositories with their state", async () => {
    setup();
    const list = await screen.findByRole("list", { name: /repositories/i });
    const items = within(list).getAllByRole("listitem").map((li) => li.textContent);
    expect(items[0]).toMatch(/octocat\/blog/);
    expect(items[1]).toMatch(/archived/i);
    expect(items[2]).toMatch(/added/i);
    expect(items[3]).toMatch(/read only/i);
    // Already added, but a monorepo may hold more sites in other folders.
    expect(within(list).getByRole("button", { name: /octocat\/site/ })).toHaveProperty("disabled", false);
  });

  it("filters, picks a branch and adds", async () => {
    const { b, onAdded, user } = setup();
    await user.type(await screen.findByRole("searchbox", { name: /filter/i }), "BLO");
    const list = screen.getByRole("list", { name: /repositories/i });
    expect(within(list).getAllByRole("listitem")).toHaveLength(1);
    await user.click(within(list).getByRole("button", { name: /octocat\/blog/ }));
    const branch = (await screen.findByRole("combobox", { name: /branch/i })) as HTMLSelectElement;
    expect(branch.value).toBe("trunk");
    await user.click(screen.getByRole("button", { name: /^add site$/i }));
    await vi.waitFor(() => expect(onAdded).toHaveBeenCalled());
    expect(b.calls.find((c) => c.method === "addSite")?.args).toEqual(["https://github.com/octocat/blog.git", "trunk", "acc1", undefined]);
  });

  it("links to installing the app and notes truncation", async () => {
    const { b, user } = setup(true);
    await user.click(await screen.findByRole("button", { name: /install the app/i }));
    expect(b.calls.find((c) => c.method === "openUrl")?.args).toEqual(["https://github.com/apps/test/installations/new"]);
    expect(screen.getByText(/not all repositories are listed/i)).toBeTruthy();
  });

  it("adds a site from a folder of a repository that already has one", async () => {
    const { b, onAdded, user } = setup();
    await user.click(await screen.findByRole("button", { name: /octocat\/blog/ }));
    await user.click(await screen.findByRole("button", { name: /add site/i }));
    await vi.waitFor(() => expect(onAdded).toHaveBeenCalledTimes(1));
    // The repo now has a whole-repository site, so a folder overlaps it.
    await b.addSite("https://github.com/octocat/mono.git", "main", "acc1", "apps/blog");
    await expect(b.addSite("https://github.com/octocat/mono.git", "main", "acc1", "apps/docs")).resolves.toMatchObject({ root: "apps/docs", name: "octocat/mono/apps/docs" });
    await expect(b.addSite("https://github.com/octocat/mono.git", "main", "acc1", "apps")).rejects.toThrow(/already a site/);
  });

  it("passes the folder", async () => {
    const { b, user } = setup();
    await user.click(await screen.findByRole("button", { name: /octocat\/blog/ }));
    await user.type(await screen.findByLabelText(/folder/i), "apps/blog");
    await user.click(screen.getByRole("button", { name: /add site/i }));
    await vi.waitFor(() => expect(b.calls.find((c) => c.method === "addSite")?.args[3]).toBe("apps/blog"));
  });

  it("keeps the choice when adding fails", async () => {
    const { b, user } = setup();
    b.fail("addSite", new Error("the app is not installed on octocat/blog"));
    await user.click(await screen.findByRole("button", { name: /octocat\/blog/ }));
    await user.click(await screen.findByRole("button", { name: /^add site$/i }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/not installed/);
    expect(screen.getByRole("combobox", { name: /branch/i })).toBeTruthy();
  });

  it("adds a site on another host with a token", async () => {
    const { b, onAdded, user } = setup();
    await user.click(await screen.findByText(/other git host/i));
    await user.type(screen.getByLabelText(/repository url/i), "https://git.example.com/me/site.git");
    const token = screen.getByLabelText(/access token/i) as HTMLInputElement;
    expect(token.type).toBe("password");
    await user.type(token, "s3cret");
    await user.click(screen.getByRole("button", { name: /check repository/i }));
    expect(await screen.findByRole("combobox", { name: /branch/i })).toBeTruthy();
    expect(token.value).toBe("");
    await user.click(screen.getByRole("button", { name: /^add site$/i }));
    await vi.waitFor(() => expect(onAdded).toHaveBeenCalled());
    const add = b.calls.find((c) => c.method === "addAccount")!.args[0] as { host: string; token: string };
    expect(add).toMatchObject({ host: "https://git.example.com/me/site.git", token: "s3cret" });
    expect(b.calls.find((c) => c.method === "addSite")?.args).toEqual(["https://git.example.com/me/site.git", "main", "acc2", undefined]);
  });
});
