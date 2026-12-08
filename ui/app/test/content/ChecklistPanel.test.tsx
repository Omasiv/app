import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ChecklistPanel, type CheckRow } from "../../src/content/panel";

const rows: CheckRow[] = [
  { id: "fields", label: "Fields are valid", state: "ok", detail: "Nothing to fix" },
  {
    id: "links",
    label: "Links work",
    state: "warn",
    detail: "2 broken",
    action: { label: "Show links", onPress: vi.fn() },
  },
  { id: "images", label: "Images load", state: "pending", detail: "Checking" },
];

test("each row shows its label, what it says and a state", () => {
  render(<ChecklistPanel rows={rows} />);
  expect(screen.getByText("Fields are valid")).toBeTruthy();
  expect(screen.getByText("2 broken")).toBeTruthy();
  expect(screen.getByText("OK")).toBeTruthy();
  expect(screen.getByText("To fix")).toBeTruthy();
  expect(screen.getByText("Checking", { selector: ".pr-check-side *" })).toBeTruthy();
});

test("a row that needs doing offers its fix", async () => {
  const user = userEvent.setup();
  render(<ChecklistPanel rows={rows} />);
  await user.click(screen.getByRole("button", { name: "Show links" }));
  expect(rows[1]!.action!.onPress).toHaveBeenCalledTimes(1);
  expect(screen.getAllByRole("button")).toHaveLength(1);
});
