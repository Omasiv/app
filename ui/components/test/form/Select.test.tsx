import { expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import { Select } from "../../src";
import { renderThemed } from "../support/render";

it("renders an accessible pill-sized bare filter control", () => {
  renderThemed(
    <Select
      bare
      label="Filter by tag"
      size="pill"
      value="all"
      onChange={vi.fn()}
      options={[{ value: "all", label: "All tags" }]}
    />,
  );
  const select = screen.getByRole("combobox", { name: "Filter by tag" }) as HTMLSelectElement;
  expect(select.style.height).toBe("34px");
  expect(select.style.borderRadius).toBe("17px");
});
