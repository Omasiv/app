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
  it("shows Clear only while there is text, and focuses on mount when asked", async () => {
    const onClear = vi.fn();
    const none = renderThemed(
      <SearchPill label="Search" value="" onChange={() => {}} onClear={onClear} />,
    );
    expect(screen.queryByRole("button", { name: "Clear search" })).toBeNull();
    none.unmount();
    renderThemed(
      <SearchPill label="Search" value="abc" onChange={() => {}} onClear={onClear} autoFocus />,
    );
    expect(document.activeElement).toBe(screen.getByRole("searchbox"));
    await userEvent.click(screen.getByRole("button", { name: "Clear search" }));
    expect(onClear).toHaveBeenCalled();
  });
  it("Kbd shows a key", () => {
    renderThemed(<Kbd>⌘S</Kbd>);
    expect(screen.getByText("⌘S")).toBeTruthy();
  });
});
