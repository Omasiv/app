import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Inspector } from "../../src/content/panel";

const body = "# Intro\n\ntext\n\n## Details\n";
const base = {
  body,
  links: null,
  onReveal: vi.fn(),
  onOpenEntry: vi.fn(),
  preview: <p>rendered</p>,
  relations: null,
  history: null,
};

test("shows the tab it is given and offers the others", async () => {
  const onTab = vi.fn();
  render(<Inspector {...base} tab="preview" onTab={onTab} />);
  expect(screen.getByText("rendered")).toBeTruthy();
  expect(screen.getByRole("tab", { name: "Preview" }).getAttribute("aria-selected")).toBe("true");
  await userEvent.setup().click(screen.getByRole("tab", { name: "Outline" }));
  expect(onTab).toHaveBeenCalledWith("outline");
});

test("the outline lists headings and moves the editor to one", async () => {
  const onReveal = vi.fn();
  render(<Inspector {...base} tab="outline" onTab={() => {}} onReveal={onReveal} />);
  await userEvent.setup().click(screen.getByRole("button", { name: "Details" }));
  expect(onReveal).toHaveBeenCalledWith(5);
});

test("the links tab counts broken links", () => {
  const links = {
    outgoing: [{ url: "/x/", text: "x", status: "broken", bodyLine: 1, col: 1 }],
    incoming: [],
  } as never;
  render(<Inspector {...base} tab="links" onTab={() => {}} links={links} />);
  expect(screen.getByRole("tab", { name: /Links/ }).textContent).toContain("1");
});
