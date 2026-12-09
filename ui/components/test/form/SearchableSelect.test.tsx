import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { SearchableSelect } from "../../src";
import { renderThemed } from "../support/render";

const options = ["Avenir", "Charter", "Georgia", "Palatino"].map((name) => ({
  value: name,
  label: name,
  style: { fontFamily: `'${name}', serif` },
}));

describe("SearchableSelect", () => {
  it("opens a list, filters it as you type, and takes the choice", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    renderThemed(
      <SearchableSelect label="Font family" value="Avenir" options={options} onChange={onChange} />,
    );
    await user.click(screen.getByRole("button", { name: "Font family" }));
    await user.type(screen.getByRole("searchbox"), "char");

    const shown = screen.getAllByRole("option").map((o) => o.textContent);
    expect(shown).toEqual(["Charter"]);
    await user.click(screen.getByRole("option", { name: "Charter" }));
    expect(onChange).toHaveBeenCalledWith("Charter");
  });

  it("draws each choice in its own style", async () => {
    const user = userEvent.setup();
    renderThemed(
      <SearchableSelect label="Font family" value="Avenir" options={options} onChange={() => {}} />,
    );
    await user.click(screen.getByRole("button", { name: "Font family" }));
    expect(screen.getByRole("option", { name: "Palatino" }).style.fontFamily).toContain("Palatino");
  });

  it("takes the first match when Enter is pressed in the search", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    renderThemed(
      <SearchableSelect label="Font family" value="Avenir" options={options} onChange={onChange} />,
    );
    await user.click(screen.getByRole("button", { name: "Font family" }));
    await user.type(screen.getByRole("searchbox"), "geo{enter}");
    expect(onChange).toHaveBeenCalledWith("Georgia");
  });
});
