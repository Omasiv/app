import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { TitleInput } from "../../src";
import { renderThemed } from "../support/render";

describe("TitleInput", () => {
  it("is named by its label and reports what is typed", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    renderThemed(<TitleInput label="Title" value="" onChange={onChange} placeholder="Untitled" />);
    const box = screen.getByRole("textbox", { name: "Title" });
    expect(box.getAttribute("placeholder")).toBe("Untitled");
    await user.type(box, "A");
    expect(onChange).toHaveBeenCalledWith("A");
  });

  it("can be read-only and marked invalid", () => {
    renderThemed(<TitleInput label="Title" value="Hi" onChange={() => {}} readOnly invalid />);
    const box = screen.getByRole("textbox", { name: "Title" });
    expect(box.hasAttribute("readonly")).toBe(true);
    expect(box.getAttribute("aria-invalid")).toBe("true");
  });
});
