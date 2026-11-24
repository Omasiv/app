import { afterEach, describe, expect, it, vi } from "vitest";
import { act, render, screen, within } from "@testing-library/react";
import { ToastProvider, useToast, type ToastApi } from "../../src";
import { renderThemed } from "../support/render";

let api: ToastApi;
function Grab() {
  api = useToast();
  return null;
}
const setup = (duration = 1000) =>
  renderThemed(
    <ToastProvider duration={duration}>
      <Grab />
    </ToastProvider>,
  );
const toastEl = (title: string) => screen.getByText(title).closest("[data-toast]") as HTMLElement;

afterEach(() => {
  act(() => api?.dismissAll());
  vi.useRealTimers();
});

describe("toasts", () => {
  it("shows several at once, info as status and error as alert", async () => {
    setup();
    act(() => {
      api.toast({ title: "Saved", kind: "success" });
      api.toast({ title: "Push failed", body: "Network down", kind: "error" });
    });
    expect(await screen.findByText("Saved")).toBeTruthy();
    expect(screen.getByText("Network down")).toBeTruthy();
    expect(toastEl("Saved").getAttribute("role")).toBe("status");
    expect(toastEl("Push failed").getAttribute("role")).toBe("alert");
    act(() => void api.toast({ title: "Careful", kind: "warn" }));
    expect((await screen.findByText("Careful")).closest("[data-toast]")?.getAttribute("role")).toBe(
      "status",
    );
  });

  it("every toast goes by itself; errors stay twice as long", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    setup(1000);
    act(() => {
      api.toast({ title: "Synced" });
      api.toast({ title: "Broken", kind: "error" });
    });
    expect(await screen.findByText("Synced")).toBeTruthy();
    expect(screen.getByText("Broken")).toBeTruthy();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(1500);
    });
    expect(screen.queryByText("Synced")).toBeNull();
    expect(screen.getByText("Broken")).toBeTruthy();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2500);
    });
    expect(screen.queryByText("Broken")).toBeNull();
  });

  it("dismiss removes only that toast; actions run and dismiss", async () => {
    setup();
    const onPress = vi.fn();
    act(() => {
      api.toast({ title: "One", kind: "warn" });
      api.toast({ title: "Two", kind: "info", action: { label: "Undo", onPress } });
    });
    await screen.findByText("Two");
    act(() => within(toastEl("One")).getByRole("button", { name: "Dismiss" }).click());
    await vi.waitFor(() => expect(screen.queryByText("One")).toBeNull());
    expect(screen.getByText("Two")).toBeTruthy();
    act(() => within(toastEl("Two")).getByRole("button", { name: "Undo" }).click());
    expect(onPress).toHaveBeenCalledTimes(1);
    await vi.waitFor(() => expect(screen.queryByText("Two")).toBeNull());
  });

  it("useToast needs a provider", () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    expect(() => render(<Grab />)).toThrow("useToast needs a ToastProvider");
  });
});
