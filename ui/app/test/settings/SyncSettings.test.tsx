import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SyncSettings } from "../../src/settings/SyncSettings";

describe("SyncSettings", () => {
  it("offers the presets with what each does, the current one chosen", () => {
    render(<SyncSettings cadence="relaxed" onCadence={() => {}} />);
    const group = screen.getByRole("radiogroup", { name: "Background sync" });
    expect(group).toBeTruthy();
    expect(
      screen.getAllByRole("radio", { name: /Frequent|Balanced|Relaxed|Manual only/ }),
    ).toHaveLength(4);
    expect((screen.getByRole("radio", { name: /Relaxed/ }) as HTMLInputElement).checked).toBe(true);
    expect((screen.getByRole("radio", { name: /Balanced/ }) as HTMLInputElement).checked).toBe(
      false,
    );
    expect(screen.getByText(/Sends your saves 30 seconds after you stop/)).toBeTruthy();
  });
  it("reports the preset picked", async () => {
    const onCadence = vi.fn();
    render(<SyncSettings cadence="balanced" onCadence={onCadence} />);
    await userEvent.click(screen.getByRole("radio", { name: /Frequent/ }));
    expect(onCadence).toHaveBeenCalledWith("frequent");
  });
  it("warns that manual means saves stay on this device until Sync is pressed", () => {
    render(<SyncSettings cadence="manual" onCadence={() => {}} />);
    expect(screen.getByText(/saves stay safe on this device/i)).toBeTruthy();
  });
});
