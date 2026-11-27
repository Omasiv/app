import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { Checkbox, Chip, TagInput } from "../../src";
import { renderThemed } from "../support/render";

function Harness({ initial = [] as string[], onChange = vi.fn() }) {
  const [tags, setTags] = useState(initial);
  return (
    <TagInput
      label="Tags"
      value={tags}
      onChange={(t) => {
        setTags(t);
        onChange(t);
      }}
    />
  );
}

describe("TagInput", () => {
  it("adds a tag on Enter and on a comma, and ignores duplicates", async () => {
    const onChange = vi.fn();
    renderThemed(<Harness onChange={onChange} />);
    const box = screen.getByRole("textbox", { name: "Tags" });
    await userEvent.type(box, "go{Enter}");
    await userEvent.type(box, "web,go,");
    expect(onChange).toHaveBeenLastCalledWith(["go", "web"]);
    expect(screen.getByRole("button", { name: "Remove go" })).toBeTruthy();
  });

  it("adds what is typed when the field is left, so nothing is lost", async () => {
    const onChange = vi.fn();
    renderThemed(<Harness onChange={onChange} />);
    await userEvent.type(screen.getByRole("textbox", { name: "Tags" }), "kept");
    await userEvent.tab();
    expect(onChange).toHaveBeenLastCalledWith(["kept"]);
  });

  it("removes a tag from its button and the last one with Backspace", async () => {
    const onChange = vi.fn();
    renderThemed(<Harness initial={["a", "b", "c"]} onChange={onChange} />);
    await userEvent.click(screen.getByRole("button", { name: "Remove b" }));
    expect(onChange).toHaveBeenLastCalledWith(["a", "c"]);
    await userEvent.click(screen.getByRole("textbox", { name: "Tags" }));
    await userEvent.keyboard("{Backspace}");
    expect(onChange).toHaveBeenLastCalledWith(["a"]);
  });
});

describe("Checkbox sample slot", () => {
  it("keeps the sample out of the name and in a fixed-width slot", () => {
    renderThemed(
      <Checkbox checked onChange={() => {}} label="Entry" sample={<svg data-testid="s" />} />,
    );
    expect(screen.getByRole("checkbox", { name: "Entry" })).toBeTruthy();
    expect(screen.getByTestId("s").parentElement?.getAttribute("aria-hidden")).toBe("true");
  });
});

describe("Chip check", () => {
  it("shows a check mark when a checked chip is on, and not when off", () => {
    const on = renderThemed(
      <Chip check pressed>
        Site
      </Chip>,
    );
    expect(on.container.querySelector("[data-chip-check]")).toBeTruthy();
    on.unmount();
    const off = renderThemed(<Chip check>Site</Chip>);
    expect(off.container.querySelector("[data-chip-check]")).toBeNull();
  });
});
