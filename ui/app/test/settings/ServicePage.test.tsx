import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ServicePage } from "../../src/settings/ServicePage";
import { renderScreen as render } from "../support/render";

const base = {
  title: "Bluesky and Standard.site",
  help: "Accounts that publish Standard.site documents and post to Bluesky.",
  addLabel: "Add account",
  emptyTitle: "No accounts yet",
  emptyText: "Add one to get started.",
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
    expect(screen.getByRole("heading", { name: "No accounts yet" })).toBeTruthy();
    expect(screen.getByText("Add one to get started.")).toBeTruthy();
    // Add stays in the header, the one add control on the page.
    expect(screen.getAllByRole("button", { name: "Add account" })).toHaveLength(1);
    expect(screen.queryByRole("textbox")).toBeNull();
  });

  it("shows the rows, with Add in the header", () => {
    render(
      <ServicePage {...base} count={2}>
        <p>first row</p>
        <p>second row</p>
      </ServicePage>,
    );
    expect(screen.getByRole("button", { name: "Add account" })).toBeTruthy();
    expect(screen.getByText("first row")).toBeTruthy();
    expect(screen.getByText("second row")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "No accounts yet" })).toBeNull();
  });

  it("shows a loading state and no empty text until the list has loaded", () => {
    render(
      <ServicePage {...base} loaded={false}>
        {null}
      </ServicePage>,
    );
    expect(screen.queryByRole("heading", { name: "No accounts yet" })).toBeNull();
  });

  it("shows the error, not the empty text, when the list fails to load", () => {
    render(
      <ServicePage {...base} error="The server did not answer.">
        {null}
      </ServicePage>,
    );
    expect(screen.getByRole("alert").textContent).toMatch(/did not answer/);
    expect(screen.queryByRole("heading", { name: "No accounts yet" })).toBeNull();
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

  it("has no Add button in the header while the list is loading", () => {
    render(
      <ServicePage {...base} loaded={false} count={0}>
        {null}
      </ServicePage>,
    );
    expect(screen.queryByRole("button", { name: "Add account" })).toBeNull();
  });

  it("uses the centred empty layout with one call to action when there are no accounts", () => {
    const { container } = render(
      <ServicePage {...base} loaded count={0}>
        {null}
      </ServicePage>,
    );
    expect(container.querySelector(".svc-none .svc-empty")).toBeTruthy();
    expect(container.querySelector(".svc-list")).toBeNull();
    expect(screen.getAllByRole("button", { name: "Add account" })).toHaveLength(1);
  });
});
