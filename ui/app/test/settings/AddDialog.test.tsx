import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { AddDialog } from "../../src/settings/AddDialog";
import { renderScreen as render } from "../support/render";

const base = {
  open: true,
  title: "Add a Bluesky account",
  description: "Your handle, or the domain you use as one.",
  primaryLabel: "Sign in",
  onSubmit: () => {},
  onClose: () => {},
};

describe("AddDialog", () => {
  it("shows the title, the description, the fields and the footer when open", () => {
    render(
      <AddDialog {...base}>
        <label>
          Bluesky handle
          <input />
        </label>
      </AddDialog>,
    );
    expect(screen.getByRole("heading", { name: base.title })).toBeTruthy();
    expect(screen.getByText(base.description)).toBeTruthy();
    expect(screen.getByLabelText("Bluesky handle")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Cancel" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Sign in" })).toBeTruthy();
  });

  it("shows nothing when closed", () => {
    render(
      <AddDialog {...base} open={false}>
        {null}
      </AddDialog>,
    );
    expect(screen.queryByRole("heading", { name: base.title })).toBeNull();
  });

  it("Cancel calls onClose", async () => {
    const onClose = vi.fn();
    const user = userEvent.setup();
    render(
      <AddDialog {...base} onClose={onClose}>
        {null}
      </AddDialog>,
    );
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("pressing Enter in a field submits the form", async () => {
    const onSubmit = vi.fn();
    const user = userEvent.setup();
    render(
      <AddDialog {...base} onSubmit={onSubmit}>
        <label>
          Bluesky handle
          <input />
        </label>
      </AddDialog>,
    );
    await user.type(screen.getByLabelText("Bluesky handle"), "alice.bsky.social{Enter}");
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it("the primary action is disabled while busy", () => {
    render(
      <AddDialog {...base} busy>
        {null}
      </AddDialog>,
    );
    expect((screen.getByRole("button", { name: "Sign in" }) as HTMLButtonElement).disabled).toBe(
      true,
    );
  });

  it("shows the error inside the dialog", () => {
    render(
      <AddDialog {...base} error="That handle is not on Bluesky.">
        {null}
      </AddDialog>,
    );
    expect(screen.getByRole("alert").textContent).toMatch(/not on Bluesky/);
  });
});
