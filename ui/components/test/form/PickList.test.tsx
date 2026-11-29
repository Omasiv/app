import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { PickList } from "../../src";
import { renderThemed } from "../support/render";

const items = [
  { value: "a", label: "Alpha" },
  { value: "b", label: "Beta", detail: "main" },
];

function Host({ disabled }: { disabled?: boolean }) {
  const [v, setV] = useState("");
  return <PickList label="Sites" items={items} value={v} onChange={setV} disabled={disabled} />;
}

describe("PickList", () => {
  it("chooses a row and marks it pressed", async () => {
    const user = userEvent.setup();
    renderThemed(<Host />);
    await user.click(screen.getByRole("button", { name: /Beta/ }));
    expect(screen.getByRole("button", { name: /Beta/ }).getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByRole("button", { name: "Alpha" }).getAttribute("aria-pressed")).toBe(
      "false",
    );
  });

  it("narrows by search and says when nothing matches", async () => {
    const user = userEvent.setup();
    renderThemed(<Host />);
    await user.type(screen.getByRole("searchbox", { name: "Search sites" }), "alp");
    expect(screen.queryByRole("button", { name: /Beta/ })).toBeNull();
    await user.clear(screen.getByRole("searchbox", { name: "Search sites" }));
    await user.type(screen.getByRole("searchbox", { name: "Search sites" }), "zzz");
    expect(screen.getByText(/No match for/)).toBeTruthy();
  });

  it("shows the empty text with no items", () => {
    renderThemed(<PickList label="Sites" items={[]} value="" onChange={() => {}} empty="None" />);
    expect(screen.getByText("None")).toBeTruthy();
  });
});
