import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Kbd, SearchPill } from "../../src";
import { renderThemed } from "../support/render";

describe("SearchPill", () => {
  it("is a named search box that reports typing and shows its shortcut", async () => {
    const onChange = vi.fn();
    renderThemed(<SearchPill label="Search entries" value="" onChange={onChange} shortcut="⌘K" />);
    expect(screen.getByRole("searchbox").parentElement?.querySelector("svg")).toBeTruthy();
    await userEvent.type(screen.getByRole("searchbox", { name: "Search entries" }), "a");
    expect(onChange).toHaveBeenCalledWith("a");
    expect(screen.getByText("⌘K")).toBeTruthy();
  });
  it("Kbd shows a key", () => {
    renderThemed(<Kbd>⌘S</Kbd>);
    expect(screen.getByText("⌘S")).toBeTruthy();
  });
});
