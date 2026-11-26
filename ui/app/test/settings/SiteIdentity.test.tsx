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
    expect(b.calls.some((c) => c.method === "setSiteIcon")).toBe(true);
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

it("asks which icon to keep, including an oversized icon", async () => {
  const b = createFakeBridge(sampleSeed());
  const small = {
    url: "https://example.com/favicon.svg",
    type: "image/svg+xml",
    size: 300,
    tooLarge: false,
    data: "data:image/svg+xml;base64,AAAA",
  };
  const large = {
    ...small,
    url: "https://example.com/favicon.ico",
    size: 80000,
    tooLarge: true,
    data: "data:image/png;base64,BBBB",
  };
  const find = vi.spyOn(b, "findSiteIcons").mockResolvedValue([small, large]);
  const keep = vi.spyOn(b, "setSiteIcon");
  const site = { ...(await b.listSites())[0]!, liveUrl: "https://example.com" };
  const changed = vi.fn();
  render(<SiteIdentity bridge={b} site={site} onChanged={changed} />);
  await userEvent.click(screen.getByRole("button", { name: "Fetch icon" }));
  expect(await screen.findByRole("dialog", { name: "Choose an icon" })).toBeTruthy();
  expect(find).toHaveBeenCalledWith(site.id);
  expect(keep).not.toHaveBeenCalled();
  expect(screen.getByText("Too large")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Add anyway" }));
  await waitFor(() => expect(changed).toHaveBeenCalledOnce());
  expect(keep).toHaveBeenCalledWith(site.id, large.data);
  expect(screen.queryByRole("dialog")).toBeNull();
});
