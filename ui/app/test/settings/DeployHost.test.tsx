import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { DeployHost } from "../../src/settings/DeployHost";

describe("DeployHost", () => {
  it("connects a token, links a project and unlinks it", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const site = (await bridge.listSites())[0]!;
    render(<DeployHost bridge={bridge} site={site} />);
    const u = userEvent.setup();
    await u.type(await screen.findByLabelText("Cloudflare API token"), "wrong");
    await u.click(screen.getByRole("button", { name: "Connect" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/refused the token/);
    await u.clear(screen.getByLabelText("Cloudflare API token"));
    await u.type(screen.getByLabelText("Cloudflare API token"), "good-token");
    await u.click(screen.getByRole("button", { name: "Connect" }));
    await u.selectOptions(await screen.findByLabelText("Pages project"), "pages/acc1/blog");
    await u.click(screen.getByRole("button", { name: "Link" }));
    expect(await screen.findByText("blog")).toBeTruthy();
    expect((await bridge.getDeployHost(site.id)).link?.project).toBe("blog");
    await u.click(screen.getByRole("button", { name: "Unlink" }));
    expect(await screen.findByLabelText("Pages project")).toBeTruthy();
  });
});
