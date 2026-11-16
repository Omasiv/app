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
