import { describe, expect, it } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "./App";
import { createFakeBridge, sampleSeed } from "./fakeBridge";

describe("App", () => {
  it("starts onboarding with no sites", async () => {
    render(<App bridge={createFakeBridge({})} />);
    expect(await screen.findByRole("heading", { name: /sign in with github/i })).toBeTruthy();
  });

  it("runs first-time setup: sign in, add a site, land in it", async () => {
    const seed = sampleSeed();
    const sites = seed.sites!;
    seed.sites = [];
    seed.accounts = [];
    seed.repositories = { repositories: [{ fullName: "octocat/site", cloneUrl: sites[0].repoUrl, htmlUrl: "", defaultBranch: "main", private: false, archived: false, canPush: true, added: false }], installUrl: "", truncated: false };
    const b = createFakeBridge(seed);
    const user = userEvent.setup();
    render(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /sign in with github/i }));
    await screen.findByText("WDJB-MJHT");
    b.resolveSignIn("signin1");
    await user.click(await screen.findByRole("button", { name: /octocat\/site/ }));
    await user.click(await screen.findByRole("button", { name: /^add site$/i }));
    expect(await screen.findByRole("heading", { name: "Posts", level: 1 })).toBeTruthy();
  });

  it("shows the site, its collections and drafts", async () => {
    render(<App bridge={createFakeBridge(sampleSeed())} />);
    const nav = await screen.findByRole("navigation");
    expect(await within(nav).findByRole("button", { name: "Posts" })).toBeTruthy();
    expect(within(nav).getByRole("button", { name: "pages" })).toBeTruthy(); // no label: the name
    expect(within(nav).getByRole("button", { name: /drafts \(0\)/i })).toBeTruthy();
    expect(within(nav).getByText("octocat/site")).toBeTruthy();
  });

  it("opens a collection", async () => {
    render(<App bridge={createFakeBridge(sampleSeed())} />);
    await userEvent.click(await screen.findByRole("button", { name: "pages" }));
    expect(await screen.findByRole("heading", { name: "pages", level: 1 })).toBeTruthy();
  });

  it("dirty guard", async () => {
    const user = userEvent.setup();
    render(<App bridge={createFakeBridge(sampleSeed())} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: "pages" }));
    expect(await screen.findByText(/discard unsaved changes/i)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /cancel/i }));
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello!");
    await user.click(screen.getByRole("button", { name: "pages" }));
    await user.click(await screen.findByRole("button", { name: /discard/i }));
    expect(await screen.findByRole("heading", { name: "pages", level: 1 })).toBeTruthy();
  });

  it("saving updates the drafts count and the drafts screen opens entries", async () => {
    const user = userEvent.setup();
    render(<App bridge={createFakeBridge(sampleSeed())} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await user.click(await screen.findByRole("button", { name: /drafts \(1\)/i }));
    await user.click(await screen.findByRole("button", { name: /Hello!/ }));
    expect(((await screen.findByLabelText(/^Title/)) as HTMLInputElement).value).toBe("Hello!");
  });

  it("syncs and reports the result", async () => {
    const b = createFakeBridge(sampleSeed());
    render(<App bridge={b} />);
    await userEvent.click(await screen.findByRole("button", { name: /^sync$/i }));
    expect(await screen.findByRole("status")).toHaveProperty("textContent", expect.stringMatching(/synced/i));
    expect(b.calls.some((c) => c.method === "sync" && c.args[0] === "site1")).toBe(true);
    b.fail("sync", new Error("could not reach github.com"));
    await userEvent.click(screen.getByRole("button", { name: /^sync$/i }));
    expect(await screen.findByRole("alert")).toHaveProperty("textContent", expect.stringMatching(/could not reach github.com/));
  });

  it("shows a schema error instead of a blank screen", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("getSchema", new Error("pressroom.yml: line 3: bad indentation"));
    render(<App bridge={b} />);
    expect(await screen.findByRole("alert")).toHaveProperty("textContent", expect.stringMatching(/bad indentation/));
  });
});
