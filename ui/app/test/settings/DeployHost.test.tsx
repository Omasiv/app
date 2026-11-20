import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { DeployHost, DeployHostAccounts } from "../../src/settings/DeployHost";

describe("Deploy hosts (account settings)", () => {
  it("connects a token (a wrong one is refused) and can remove it", async () => {
    const bridge = createFakeBridge(sampleSeed());
    render(<DeployHostAccounts bridge={bridge} />);
    const u = userEvent.setup();
    await u.type(await screen.findByLabelText("Cloudflare API token"), "wrong");
    await u.click(screen.getByRole("button", { name: "Connect" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/refused the token/);
    await u.clear(screen.getByLabelText("Cloudflare API token"));
    await u.type(screen.getByLabelText("Cloudflare API token"), "good-token");
    await u.click(screen.getByRole("button", { name: "Connect" }));
    expect(await screen.findByText("Connected")).toBeTruthy();
    await u.click(screen.getByRole("button", { name: "Remove token" }));
    expect(await screen.findByLabelText("Cloudflare API token")).toBeTruthy();
  });
});

describe("DeployHost (a site's Settings > Deploy)", () => {
  it("points to the account settings when no host is connected", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const site = (await bridge.listSites())[0]!;
    const open = vi.fn();
    render(<DeployHost bridge={bridge} site={site} onOpenAccounts={open} />);
    await userEvent.click(await screen.findByRole("button", { name: "Connect a host" }));
    expect(open).toHaveBeenCalled();
  });

  it("links a project from a connected host and unlinks it", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const site = (await bridge.listSites())[0]!;
    await bridge.saveDeployHostToken("cloudflare-pages", "good-token");
    render(<DeployHost bridge={bridge} site={site} onOpenAccounts={() => {}} />);
    const u = userEvent.setup();
    await screen.findByRole("option", { name: /blog/ }); // the projects load after the host is known
    await u.selectOptions(screen.getByLabelText("Project"), "pages/acc1/blog");
    await u.click(screen.getByRole("button", { name: "Link" }));
    expect(await screen.findByText("blog")).toBeTruthy();
    expect((await bridge.getDeployHost(site.id)).link?.project).toBe("blog");
    await u.click(screen.getByRole("button", { name: "Unlink" }));
    expect(await screen.findByLabelText("Project")).toBeTruthy();
  });
});
