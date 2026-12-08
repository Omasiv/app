import { render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { Inspector } from "../../src/content/panel";

const base = {
  links: null,
  onReveal: vi.fn(),
  onOpenEntry: vi.fn(),
  preview: <p>rendered</p>,
  relations: <p>related</p>,
  checklist: <p>things to check</p>,
  crosspost: <p>posted where</p>,
  info: <p>earlier versions</p>,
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
  rerender(<Inspector {...base} tab="info" />);
  expect(screen.getByRole("region", { name: "Info" })).toBeTruthy();
  expect(screen.getByText("earlier versions")).toBeTruthy();
});

test("cross-posts are their own panel", () => {
  render(<Inspector {...base} tab="crosspost" />);
  expect(screen.getByRole("region", { name: "Cross-post" })).toBeTruthy();
  expect(screen.getByText("posted where")).toBeTruthy();
});

test("the checklist is its own panel", () => {
  render(<Inspector {...base} tab="checklist" />);
  expect(screen.getByRole("region", { name: "Checklist" })).toBeTruthy();
  expect(screen.getByText("things to check")).toBeTruthy();
});
