import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { OutlinePanel } from "../../src/outline/OutlinePanel";

const items = [
  { level: 1, text: "Intro", line: 1 },
  { level: 2, text: "Setup", line: 6 },
  { level: 2, text: "Usage", line: 12 },
];

describe("OutlinePanel", () => {
  it("lists the headings as buttons and reports the one picked", async () => {
    const onSelect = vi.fn();
    render(<OutlinePanel items={items} onSelect={onSelect} />);
    const nav = screen.getByRole("navigation", { name: "Outline" });
    expect(nav.querySelectorAll("button")).toHaveLength(3);
    await userEvent.click(screen.getByRole("button", { name: "Setup" }));
    expect(onSelect).toHaveBeenCalledWith(items[1]);
  });
  it("marks the heading the cursor is under", () => {
    render(<OutlinePanel items={items} currentLine={8} onSelect={() => {}} />);
    expect(screen.getByRole("button", { name: "Setup" }).getAttribute("aria-current")).toBe(
      "location",
    );
    expect(screen.getByRole("button", { name: "Intro" }).getAttribute("aria-current")).toBeNull();
  });
  it("marks nothing before the first heading", () => {
    render(<OutlinePanel items={items.slice(1)} currentLine={2} onSelect={() => {}} />);
    expect(document.querySelector("[aria-current]")).toBeNull();
  });
  it("says when there are no headings", () => {
    render(<OutlinePanel items={[]} onSelect={() => {}} />);
    expect(screen.getByText("No headings yet")).toBeTruthy();
  });
  it("shows depth by indent without relying on it for meaning", () => {
    render(<OutlinePanel items={items} onSelect={() => {}} />);
    expect(screen.getByRole("button", { name: "Setup" }).getAttribute("data-level")).toBe("2");
  });
});
