import { expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { Button, WritingFooter } from "../../src";
import { renderThemed } from "../support/render";

it("keeps status and actions together in a floating writing footer", () => {
  renderThemed(
    <WritingFooter status="Saved" leading={<Button>Extract selection</Button>}>
      <Button>Preview</Button>
    </WritingFooter>,
  );
  expect(screen.getByRole("status").textContent).toBe("Saved");
  expect(screen.getByRole("button", { name: "Extract selection" })).toBeTruthy();
  expect(screen.getByRole("button", { name: "Preview" })).toBeTruthy();
  expect(document.querySelector(".pr-writing-footer .pr-writing-spacer")).toBeTruthy();
});
