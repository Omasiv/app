import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { AddSiteFlow } from "../../src/onboarding/AddSiteFlow";
import { BEATS, FOUND_LOCAL_CAPTION, WELCOME } from "../../src/onboarding/scenes/beats";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

function setup(entry: "first-run" | "app", { signedIn = false } = {}) {
  const seed = sampleSeed();
  seed.sites = [];
  if (!signedIn) seed.accounts = [];
  seed.pickedFolder = "/Users/me/blog";
  const bridge = createFakeBridge(seed);
  const user = userEvent.setup();
  const { container } = render(
    <AddSiteFlow
      bridge={bridge}
      accounts={seed.accounts ?? []}
      sites={[]}
      entry={entry}
      onSignedIn={vi.fn()}
      onAdded={vi.fn()}
      onRemoved={vi.fn()}
      onOpen={vi.fn()}
      onClose={entry === "app" ? vi.fn() : undefined}
    />,
  );
  // A first run opens on the intro: go on to the welcome.
  if (entry === "first-run" && !signedIn)
    fireEvent.click(screen.getByRole("button", { name: /get started/i }));
  return { bridge, user, container };
}

describe("Guided add-site flow", () => {
  it("welcome shows the scene and the headline, without the promise list or a map", () => {
    const { container } = setup("first-run");
    expect(screen.getByRole("img", { name: WELCOME.caption })).toBeTruthy();
    expect(screen.getByRole("heading", { level: 1 }).textContent).toMatch(
      /straight into its repository/,
    );
    expect(screen.queryByText(/Your files stay yours\./)).toBeNull();
    expect(container.querySelector(".sc-map")).toBeNull();
  });

  it("welcome carries one supporting line, a labelled Works with list and the actions", () => {
    setup("first-run");
    expect(screen.queryByText(/There's no server in between\./)).toBeNull();
    expect(screen.queryByText(/your sign-in stays in the system keychain/)).toBeNull();
    expect(screen.getByText(/pick your repository/i)).toBeTruthy();
    const works = screen.getByRole("list", { name: "Works with" });
    expect(works.parentElement?.textContent).toContain("Works with");
    const items = within(works)
      .getAllByRole("listitem")
      .map((i) => i.textContent);
    expect(items).toEqual(["Hugo", "Zola", "Jekyll", "Astro", "Eleventy"]);
    expect(screen.getByRole("heading", { level: 1 }).textContent).toBe(
      "Write for your site, straight into its repository",
    );
    expect(screen.getByRole("button", { name: /Continue with GitHub/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: /Continue with GitLab/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: /Bitbucket or another host/ })).toBeTruthy();
    expect(screen.getByText("Open a folder")).toBeTruthy();
  });

  it("the map follows the flow and Back returns to the welcome scene", async () => {
    const { bridge, user, container } = setup("first-run");
    await user.click(screen.getByRole("button", { name: /continue with github/i }));
    expect(await screen.findByText("WDJB-MJHT")).toBeTruthy();
    expect(screen.getByText(BEATS.signin.caption)).toBeTruthy();
    expect(container.querySelector(".sc-map")?.getAttribute("data-beat")).toBe("signin");
    expect(container.querySelector(".sc-map")?.getAttribute("data-variant")).toBe("side");
    bridge.resolveSignIn("signin1");
    expect(await screen.findByRole("heading", { name: /which repository/i })).toBeTruthy();
    expect(screen.getByText(BEATS.repository.caption)).toBeTruthy();
    expect(container.querySelector(".sc-map")?.getAttribute("data-beat")).toBe("repository");
  });

  it("goes back to the welcome with the scene and no map", async () => {
    const { user, container } = setup("first-run");
    await user.click(screen.getByRole("button", { name: /continue with github/i }));
    await screen.findByText("WDJB-MJHT");
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.getByRole("img", { name: WELCOME.caption })).toBeTruthy();
    expect(container.querySelector(".sc-map")).toBeNull();
  });

  it("the app sheet never shows the welcome scene", () => {
    const { container } = setup("app");
    expect(screen.queryByRole("img", { name: WELCOME.caption })).toBeNull();
    expect(container.querySelector(".sc-welcome")).toBeNull();
  });

  it("the app sheet shows no map on any step", async () => {
    const { user, container } = setup("app");
    await user.click(screen.getByRole("button", { name: /continue with github/i }));
    await screen.findByText("WDJB-MJHT");
    expect(container.querySelector(".sc-map")).toBeNull();
  });

  it("Open a folder shows the local beat, and finishing shows the found beat", async () => {
    const { user, container } = setup("first-run");
    await user.click(screen.getByRole("button", { name: /open a folder/i }));
    expect(await screen.findByRole("heading", { name: "Open a folder" })).toBeTruthy();
    expect(container.querySelector(".sc-map")?.getAttribute("data-beat")).toBe("local");
    expect(screen.queryByText(/keychain/i)).toBeNull();
    await user.click(await screen.findByRole("button", { name: "Add site" }));
    await vi.waitFor(() =>
      expect(container.querySelector(".sc-map")?.getAttribute("data-beat")).toBe("found"),
    );
    // A local folder has no sync, so the found beat must not say drafts sync.
    expect(screen.getByText(FOUND_LOCAL_CAPTION)).toBeTruthy();
    expect(screen.queryByText(BEATS.found.caption)).toBeNull();
  });
});
