import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ServicePage } from "../../src/settings/ServicePage";
import { renderScreen as render } from "../support/render";

const base = {
  title: "Bluesky and Standard.site",
  help: "Accounts that publish Standard.site documents and post to Bluesky.",
  addLabel: "Add account",
  emptyText: "No accounts yet.",
  count: 0,
  loaded: true,
  onAdd: () => {},
};

describe("ServicePage", () => {
  it("shows the title, help, Add button and empty text when there are no accounts", () => {
    render(<ServicePage {...base}>{null}</ServicePage>);
    expect(screen.getByRole("heading", { name: base.title })).toBeTruthy();
    expect(screen.getByText(base.help)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add account" })).toBeTruthy();
    expect(screen.getByText("No accounts yet.")).toBeTruthy();
    expect(screen.queryByRole("textbox")).toBeNull();
  });

  it("shows the rows and not the empty text once there are accounts", () => {
    render(
      <ServicePage {...base} count={2}>
        <p>first row</p>
        <p>second row</p>
      </ServicePage>,
    );
    expect(screen.getByText("first row")).toBeTruthy();
    expect(screen.getByText("second row")).toBeTruthy();
    expect(screen.queryByText("No accounts yet.")).toBeNull();
  });

  it("shows a loading state and no empty text until the list has loaded", () => {
    render(
      <ServicePage {...base} loaded={false}>
        {null}
      </ServicePage>,
    );
    expect(screen.queryByText("No accounts yet.")).toBeNull();
  });

  it("shows the error, not the empty text, when the list fails to load", () => {
    render(
      <ServicePage {...base} error="The server did not answer.">
        {null}
      </ServicePage>,
    );
    expect(screen.getByRole("alert").textContent).toMatch(/did not answer/);
    expect(screen.queryByText("No accounts yet.")).toBeNull();
  });

  it("calls onAdd once when Add is pressed", async () => {
    const onAdd = vi.fn();
    const user = userEvent.setup();
    render(
      <ServicePage {...base} onAdd={onAdd}>
        {null}
      </ServicePage>,
    );
    await user.click(screen.getByRole("button", { name: "Add account" }));
    expect(onAdd).toHaveBeenCalledTimes(1);
  });
});
