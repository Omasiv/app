import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { CrossPostSettings, type CrossItem } from "../../src/settings/CrossPostSettings";

const item = (o: Partial<CrossItem> & { key: string; name: string }): CrossItem => ({
  icon: o.name.slice(0, 1),
  color: "#123456",
  pill: "On",
  tone: "ok",
  fact: `${o.name} fact`,
  on: true,
  panel: <p>{o.name} panel</p>,
  ...o,
});

function show(items: CrossItem[], selected = "") {
  const onSelect = vi.fn();
  const view = render(<CrossPostSettings items={items} selected={selected} onSelect={onSelect} />);
  return { onSelect, view };
}

describe("the cross-post destination list", () => {
  it("lists every destination with its status in words", () => {
    show([
      item({ key: "a", name: "Alpha" }),
      item({ key: "b", name: "Beta", pill: "Signed out", tone: "warn" }),
      item({ key: "c", name: "Gamma", pill: "Off", tone: "off", on: false }),
    ]);
    expect(within(screen.getByRole("group", { name: "Alpha" })).getByText("On")).toBeTruthy();
    expect(
      within(screen.getByRole("group", { name: "Beta" })).getByText("Signed out"),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Set up Gamma" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Edit Alpha" })).toBeTruthy();
  });

  it("shows the selected destination's settings in the detail pane, one at a time", () => {
    show([item({ key: "a", name: "Alpha" }), item({ key: "b", name: "Beta" })], "b");
    expect(screen.getByRole("group", { name: "Beta settings" })).toBeTruthy();
    expect(screen.queryByText("Alpha panel")).toBeNull();
    expect(screen.getByRole("button", { name: "Edit Beta" }).getAttribute("aria-current")).toBe(
      "true",
    );
  });

  it("asks to select another row; the shown one stays", async () => {
    const user = userEvent.setup();
    const { onSelect } = show(
      [item({ key: "a", name: "Alpha" }), item({ key: "b", name: "Beta" })],
      "a",
    );
    await user.click(screen.getByRole("button", { name: "Edit Beta" }));
    expect(onSelect).toHaveBeenLastCalledWith("b");
    onSelect.mockClear();
    await user.click(screen.getByRole("button", { name: "Edit Alpha" }));
    expect(onSelect).not.toHaveBeenCalled();
  });

  it("a fifth destination is one more row, not a new panel", () => {
    const four = ["a", "b", "c", "d"].map((k) => item({ key: k, name: k.toUpperCase() }));
    show([...four, item({ key: "e", name: "E" })]);
    expect(
      screen
        .getAllByRole("group")
        .filter((g) => !g.getAttribute("aria-label")?.endsWith("settings")),
    ).toHaveLength(5);
  });

  it("shows the first destination when none is chosen", () => {
    show([item({ key: "a", name: "Alpha" }), item({ key: "b", name: "Beta" })]);
    expect(screen.getByRole("group", { name: "Alpha settings" })).toBeTruthy();
  });
});
