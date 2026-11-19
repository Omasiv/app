import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { SiteSummary } from "@pressroom/bridge";
import { SyncSettings } from "../../src/settings/SyncSettings";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const site = async (b: ReturnType<typeof createFakeBridge>): Promise<SiteSummary> => (await b.listSites())[0];

describe("SyncSettings", () => {
  it("offers the presets with what each does, the current one chosen", async () => {
    const b = createFakeBridge(sampleSeed());
    render(<SyncSettings bridge={b} site={await site(b)} cadence="relaxed" onCadence={() => {}} onSitesChanged={() => {}} />);
    const group = screen.getByRole("radiogroup", { name: "Background sync" });
    expect(group).toBeTruthy();
    expect(screen.getAllByRole("radio", { name: /Frequent|Balanced|Relaxed|Manual only/ })).toHaveLength(4);
    expect((screen.getByRole("radio", { name: /Relaxed/ }) as HTMLInputElement).checked).toBe(true);
    expect((screen.getByRole("radio", { name: /Balanced/ }) as HTMLInputElement).checked).toBe(false);
    expect(screen.getByText(/Sends your saves 30 seconds after you stop/)).toBeTruthy();
  });
  it("reports the preset picked", async () => {
    const b = createFakeBridge(sampleSeed());
    const onCadence = vi.fn();
    render(<SyncSettings bridge={b} site={await site(b)} cadence="balanced" onCadence={onCadence} onSitesChanged={() => {}} />);
    await userEvent.click(screen.getByRole("radio", { name: /Frequent/ }));
    expect(onCadence).toHaveBeenCalledWith("frequent");
  });
  it("warns that manual means saves stay on this device until Sync is pressed", () => {
    const b = createFakeBridge(sampleSeed());
    render(<SyncSettings bridge={b} cadence="manual" onCadence={() => {}} onSitesChanged={() => {}} />);
    expect(screen.getByText(/saves stay safe on this device/i)).toBeTruthy();
  });
  it("chooses how this site keeps its saves, and says what each does", async () => {
    const b = createFakeBridge(sampleSeed());
    const onSitesChanged = vi.fn();
    render(<SyncSettings bridge={b} site={await site(b)} cadence="balanced" onCadence={() => {}} onSitesChanged={onSitesChanged} />);
    const group = screen.getByRole("radiogroup", { name: "How saves are kept" });
    expect(group).toBeTruthy();
    expect((screen.getByRole("radio", { name: /Keep every save/ }) as HTMLInputElement).checked).toBe(true);
    await userEvent.click(screen.getByRole("radio", { name: /One commit per sync/ }));
    await waitFor(() => expect(onSitesChanged).toHaveBeenCalled());
    expect(b.calls.find((c) => c.method === "setSaveHistory")?.args).toEqual(["site1", "squash"]);
    expect((await b.listSites())[0].saveHistory).toBe("squash");
  });
  it("shows the site's current choice, and a failure to change it", async () => {
    const b = createFakeBridge(sampleSeed());
    await b.setSaveHistory("site1", "squash");
    const { rerender } = render(<SyncSettings bridge={b} site={await site(b)} cadence="balanced" onCadence={() => {}} onSitesChanged={() => {}} />);
    expect((screen.getByRole("radio", { name: /One commit per sync/ }) as HTMLInputElement).checked).toBe(true);
    b.fail("setSaveHistory", new Error("repository is busy"));
    rerender(<SyncSettings bridge={b} site={await site(b)} cadence="balanced" onCadence={() => {}} onSitesChanged={() => {}} />);
    await userEvent.click(screen.getByRole("radio", { name: /Keep every save/ }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/repository is busy/);
  });
  it("has no save-history choice without a site", () => {
    const b = createFakeBridge(sampleSeed());
    render(<SyncSettings bridge={b} cadence="balanced" onCadence={() => {}} onSitesChanged={() => {}} />);
    expect(screen.queryByRole("radiogroup", { name: "How saves are kept" })).toBeNull();
  });
});
