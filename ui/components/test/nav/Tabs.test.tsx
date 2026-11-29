import { describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { TabPanel, Tabs } from "../../src";
import { renderThemed } from "../support/render";

function T() {
  const [v, setV] = useState("preview");
  return (
    <>
      <Tabs
        id="insp"
        label="Inspector"
        value={v}
        onChange={setV}
        tabs={[
          { value: "preview", label: "Preview" },
          { value: "links", label: "Links", count: 2 },
          { value: "history", label: "History" },
        ]}
      />
      <TabPanel id="insp" value={v}>
        <p>Showing {v}</p>
      </TabPanel>
    </>
  );
}

describe("Tabs surface", () => {
  it("is a bordered toolbar pill by default and a sunk track inside a panel", () => {
    const tabs = [{ value: "a", label: "A" }];
    renderThemed(
      <>
        <Tabs id="p" label="Pill" value="a" onChange={() => {}} tabs={tabs} />
        <Tabs id="i" label="Inset" value="a" onChange={() => {}} tabs={tabs} surface="inset" />
      </>,
    );
    const pill = getComputedStyle(screen.getByRole("tablist", { name: "Pill" }));
    const inset = getComputedStyle(screen.getByRole("tablist", { name: "Inset" }));
    expect(parseFloat(pill.borderTopWidth)).toBe(1);
    expect(parseFloat(inset.borderTopWidth || "0")).toBe(0);
    expect(pill.backgroundColor).not.toBe(inset.backgroundColor);
  });
  it("lights the chosen tab's label in the accent on the pill", () => {
    renderThemed(
      <Tabs
        id="p"
        label="Pill"
        value="a"
        onChange={() => {}}
        tabs={[
          { value: "a", label: "Chosen" },
          { value: "b", label: "Other" },
        ]}
      />,
    );
    const chosen = getComputedStyle(screen.getByText("Chosen"));
    const other = getComputedStyle(screen.getByText("Other"));
    expect(chosen.color).not.toBe(other.color);
    expect(Number(chosen.fontWeight)).toBe(500);
    expect(chosen.fontWeight).toBe(other.fontWeight);
  });
});

it("supports route navigation without tab-panel references", () => {
  renderThemed(
    <Tabs
      id="routes"
      label="Sections"
      value="notes"
      onChange={() => {}}
      navigation
      tabs={[
        { value: "saved", label: "Saved" },
        { value: "notes", label: "Notes" },
      ]}
    />,
  );
  const group = screen.getByRole("group", { name: "Sections" });
  const current = within(group).getByRole("button", { name: "Notes" });
  expect(current.getAttribute("aria-current")).toBe("page");
  expect(current.hasAttribute("aria-controls")).toBe(false);
  expect(within(group).queryByRole("tab")).toBeNull();
  expect(group.querySelector("[data-tabs-indicator]")).toBeTruthy();
});

it("moves the shared indicator when route tabs remount with a new selection", async () => {
  function RouteTabs() {
    const [value, setValue] = useState("saved");
    return (
      <Tabs
        key={value}
        id="route-motion-test"
        label="Sections"
        value={value}
        onChange={setValue}
        navigation
        tabs={[
          { value: "saved", label: "Saved" },
          { value: "notes", label: "Notes" },
        ]}
      />
    );
  }
  const user = userEvent.setup();
  renderThemed(<RouteTabs />);
  await waitFor(() =>
    expect(
      screen.getByRole("group", { name: "Sections" }).querySelector("[data-tabs-indicator]"),
    ).toBeTruthy(),
  );
  await user.click(screen.getByRole("button", { name: "Notes" }));
  await waitFor(() => {
    const group = screen.getByRole("group", { name: "Sections" });
    expect(within(group).getByRole("button", { name: "Notes" }).getAttribute("aria-current")).toBe(
      "page",
    );
    expect(group.querySelector("[data-tabs-indicator]")).toBeTruthy();
  });
  await waitFor(() => {
    const indicator = screen
      .getByRole("group", { name: "Sections" })
      .querySelector("[data-tabs-indicator]");
    expect(indicator?.getAttribute("style")).toContain("left");
    expect(indicator?.getAttribute("style")).toContain("260ms");
  });
});

describe("Tabs alert counts", () => {
  it("shows a problem count in the danger colours", () => {
    renderThemed(
      <Tabs
        id="a"
        label="Inspector"
        value="p"
        onChange={() => {}}
        tabs={[
          { value: "p", label: "Preview", count: 3 },
          { value: "l", label: "Links", count: 2, alert: true },
        ]}
      />,
    );
    const plain = getComputedStyle(screen.getByText("3"));
    const alert = getComputedStyle(screen.getByText("2"));
    expect(alert.color).not.toBe(plain.color);
    expect(alert.backgroundColor).not.toBe(plain.backgroundColor);
  });
});

describe("Tabs", () => {
  it("is a named tablist whose chosen tab controls the panel; counts are not in the name", () => {
    renderThemed(<T />);
    expect(screen.getByRole("tablist", { name: "Inspector" })).toBeTruthy();
    const preview = screen.getByRole("tab", { name: "Preview", selected: true });
    const links = screen.getByRole("tab", { name: "Links", selected: false });
    expect(links.textContent).toContain("2");
    expect(preview.getAttribute("aria-controls")).toBe("insp-panel");
    const panel = screen.getByRole("tabpanel");
    expect(panel.id).toBe("insp-panel");
    expect(panel.getAttribute("aria-labelledby")).toBe(preview.id);
    expect(preview.tabIndex).toBe(0);
    expect(links.tabIndex).toBe(-1);
  });
  it("a click chooses a tab; arrows move the choice and focus, wrapping", async () => {
    const user = userEvent.setup();
    renderThemed(<T />);
    await user.click(screen.getByRole("tab", { name: "Links" }));
    expect(screen.getByText("Showing links")).toBeTruthy();
    await user.keyboard("{ArrowRight}");
    const history = screen.getByRole("tab", { name: "History", selected: true });
    expect(document.activeElement).toBe(history);
    await user.keyboard("{ArrowRight}");
    expect(document.activeElement).toBe(
      screen.getByRole("tab", { name: "Preview", selected: true }),
    );
    await user.keyboard("{ArrowLeft}");
    expect(screen.getByRole("tab", { name: "History", selected: true })).toBeTruthy();
  });
});

describe("Tabs disabled", () => {
  it("does not choose a disabled tab", async () => {
    const picked: string[] = [];
    renderThemed(
      <Tabs
        id="d"
        label="Steps"
        navigation
        value="a"
        onChange={(v) => picked.push(v)}
        tabs={[
          { value: "a", label: "A" },
          { value: "b", label: "B", disabled: true },
        ]}
      />,
    );
    const b = screen.getByRole("button", { name: "B" });
    expect(b).toHaveProperty("disabled", true);
    await userEvent.setup().click(b);
    expect(picked).toEqual([]);
  });
});
