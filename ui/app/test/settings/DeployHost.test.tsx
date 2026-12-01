import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { DeployHost, DeployHostAccounts } from "../../src/settings/DeployHost";

describe("Deploy hosts (account settings)", () => {
  it("connects a token (a wrong one is refused) and can remove it", async () => {
    const bridge = createFakeBridge(sampleSeed());
    render(<DeployHostAccounts bridge={bridge} />);
    const u = userEvent.setup();
    await u.click(await screen.findByRole("button", { name: "Add account" }));
    const dialog = within(screen.getByRole("dialog"));
    await u.type(dialog.getByLabelText("Cloudflare API token"), "wrong");
    await u.click(dialog.getByRole("button", { name: "Connect" }));
    expect((await dialog.findByRole("alert")).textContent).toMatch(/refused the token/);
    await u.clear(dialog.getByLabelText("Cloudflare API token"));
    await u.type(dialog.getByLabelText("Cloudflare API token"), "good-token");
    await u.click(dialog.getByRole("button", { name: "Connect" }));
    expect(await screen.findByRole("button", { name: "Remove the Me token" })).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
    await u.click(screen.getByRole("button", { name: "Remove the Me token" }));
    expect(
      await screen.findByRole("heading", { name: "Not connected to Cloudflare" }),
    ).toBeTruthy();
  });

  it("adds a token for a second account beside the first", async () => {
    const bridge = createFakeBridge(sampleSeed());
    await bridge.saveDeployHostToken("cloudflare-pages", "good-token");
    render(<DeployHostAccounts bridge={bridge} />);
    const u = userEvent.setup();
    await u.click(await screen.findByRole("button", { name: "Add account" }));
    const dialog = within(screen.getByRole("dialog"));
    await u.type(dialog.getByLabelText("Cloudflare API token"), "good-token-2");
    await u.click(dialog.getByRole("button", { name: "Connect" }));
    const list = within(await screen.findByRole("list", { name: "Cloudflare tokens" }));
    await waitFor(() => expect(list.getAllByRole("listitem")).toHaveLength(2));
    expect(list.getByText("Work")).toBeTruthy();
  });
});

describe("Deploy hosts: the sites using each host", () => {
  it("says no site is linked yet, and where to link one", async () => {
    const bridge = createFakeBridge(sampleSeed());
    await bridge.saveDeployHostToken("cloudflare-pages", "good-token");
    render(<DeployHostAccounts bridge={bridge} sites={await bridge.listSites()} />);
    expect(await screen.findByText("No site is linked to a project yet.")).toBeTruthy();
    expect(screen.getByText(/Pick one in a site's Settings > Deploy/)).toBeTruthy();
  });

  it("lists each site with the project it deploys to, and opens that site's Deploy settings", async () => {
    const bridge = createFakeBridge(sampleSeed());
    await bridge.saveDeployHostToken("cloudflare-pages", "good-token");
    const sites = await bridge.listSites();
    await bridge.linkDeployHost(sites[0]!.id, {
      host: "cloudflare-pages",
      accountId: "acc1",
      accountName: "Me",
      project: "blog",
      kind: "pages",
      domain: "blog.pages.dev",
    });
    const open = vi.fn();
    render(<DeployHostAccounts bridge={bridge} sites={sites} onOpenSite={open} />);
    const list = within(await screen.findByRole("list", { name: "Sites using Cloudflare" }));
    expect(screen.getByRole("button", { name: "Sites using Cloudflare (1)" })).toBeTruthy(); // the subcard's caption
    const row = within(list.getByRole("listitem"));
    expect(row.getByText(sites[0]!.name)).toBeTruthy();
    expect(row.getByText("blog · blog.pages.dev")).toBeTruthy();
    expect(screen.queryByText("No site is linked to a project yet.")).toBeNull();
    await userEvent.click(row.getByRole("button", { name: `Open ${sites[0]!.name} settings` }));
    expect(open).toHaveBeenCalledWith(sites[0]!.id, "deploy");
  });

  it("marks a Worker, and leaves unlinked sites out", async () => {
    const bridge = createFakeBridge(sampleSeed());
    await bridge.saveDeployHostToken("cloudflare-pages", "good-token");
    const sites = await bridge.listSites();
    await bridge.linkDeployHost(sites[0]!.id, {
      host: "cloudflare-pages",
      accountId: "acc1",
      accountName: "Me",
      project: "site-worker",
      kind: "worker",
      tag: "t1",
      domain: "",
    });
    render(
      <DeployHostAccounts
        bridge={bridge}
        sites={[...sites, { ...sites[0]!, id: "other", name: "Not linked" }]}
      />,
    );
    const list = within(await screen.findByRole("list", { name: "Sites using Cloudflare" }));
    expect(list.getByText("site-worker (Worker)")).toBeTruthy();
    expect(list.queryByText("Not linked")).toBeNull();
  });

  it("shows no list for a host that isn't connected", async () => {
    const bridge = createFakeBridge(sampleSeed());
    render(<DeployHostAccounts bridge={bridge} sites={await bridge.listSites()} />);
    expect(
      await screen.findByRole("heading", { name: "Not connected to Cloudflare" }),
    ).toBeTruthy();
    expect(screen.queryByRole("list", { name: /Sites using/ })).toBeNull();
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
