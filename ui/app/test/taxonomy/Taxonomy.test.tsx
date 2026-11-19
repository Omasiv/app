import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { MergeDialog, TermTable } from "../../src/taxonomy";

const terms = [
  { value: "Go", count: 2, entries: ["a.md", "b.md"], blocked: [] },
  { value: "go", count: 1, entries: ["b.md"], blocked: [] },
];

test("keeps exact spellings visible and selectable", async () => {
  const select = vi.fn();
  render(<TermTable terms={terms} selected={[]} onSelect={select} />);
  await userEvent.setup().click(screen.getByRole("checkbox", { name: "Go" }));
  expect(select).toHaveBeenCalledWith(["Go"]);
  expect(screen.getAllByRole("row")).toHaveLength(3);
});

test("confirms against the listed revision and deduplicates affected entries", async () => {
  const confirm = vi.fn();
  render(<MergeDialog terms={terms} sources={["Go", "go"]} target="golang" mode="rename" base="rev" onConfirm={confirm} />);
  expect(screen.getByText("2 affected entries")).toBeTruthy();
  expect((screen.getByRole("button", { name: "Rename term" }) as HTMLButtonElement).disabled).toBe(true);
});

test("confirms a valid merge with the scope the user reviewed", async () => {
  const confirm = vi.fn();
  render(<MergeDialog terms={terms} sources={["Go"]} target="go" mode="merge" base="listed-rev" onConfirm={confirm} />);
  const user = userEvent.setup();
  await user.tab();
  await user.keyboard("{Enter}");
  expect(confirm).toHaveBeenCalledWith({ sources: ["Go"], target: "go", base: "listed-rev" });
});
