import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SiteIdentity } from "../../src/settings/SiteIdentity";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("Site name and icon (Settings > General)", () => {
  it("renames the site", async () => {
    const b = createFakeBridge(sampleSeed());
    const site = (await b.listSites())[0]!;
    const onChanged = vi.fn();
    render(<SiteIdentity bridge={b} site={site} onChanged={onChanged} />);
    const input = screen.getByRole("textbox", { name: "Site name" });
    await userEvent.clear(input);
    await userEvent.type(input, "My blog{Enter}");
    await waitFor(() => expect(onChanged).toHaveBeenCalled());
    expect((await b.listSites())[0]!.name).toBe("My blog");
  });

  it("fetches the icon once there is a live address", async () => {
    const b = createFakeBridge(sampleSeed());
    const site = { ...(await b.listSites())[0]!, liveUrl: "https://example.com" };
    const onChanged = vi.fn();
    render(<SiteIdentity bridge={b} site={site} onChanged={onChanged} />);
    await userEvent.click(screen.getByRole("button", { name: "Fetch icon" }));
    await waitFor(() => expect(onChanged).toHaveBeenCalled());
    expect(b.calls.some((c) => c.method === "refreshSiteIcon")).toBe(true);
  });

  it("can't fetch an icon without a live address", async () => {
    const b = createFakeBridge(sampleSeed());
    const site = { ...(await b.listSites())[0]!, liveUrl: undefined };
    render(<SiteIdentity bridge={b} site={site} onChanged={() => {}} />);
    expect((screen.getByRole("button", { name: "Fetch icon" }) as HTMLButtonElement).disabled).toBe(
      true,
    );
  });
});
