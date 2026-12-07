import { render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { Inspector } from "../../src/content/panel";

const base = {
  links: null,
  onReveal: vi.fn(),
  onOpenEntry: vi.fn(),
  preview: <p>rendered</p>,
  relations: <p>related</p>,
  history: <p>earlier versions</p>,
};

test("shows the panel it is given, named for it", () => {
  render(<Inspector {...base} tab="preview" />);
  expect(screen.getByText("rendered")).toBeTruthy();
  expect(screen.getByRole("region", { name: "Preview" })).toBeTruthy();
});

test("switches panels with the tab it is given; there is no tab strip", () => {
  const { rerender } = render(<Inspector {...base} tab="relations" />);
  expect(screen.getByText("related")).toBeTruthy();
  expect(screen.queryByText("rendered")).toBeNull();
  expect(screen.queryByRole("tab")).toBeNull();
  rerender(<Inspector {...base} tab="history" />);
  expect(screen.getByRole("region", { name: "History" })).toBeTruthy();
  expect(screen.getByText("earlier versions")).toBeTruthy();
});
