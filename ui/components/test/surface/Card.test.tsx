import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Card, CardGrid } from "../../src";
import { renderThemed } from "../support/render";

describe("Card", () => {
  it("opens as a whole, while its actions work on their own", async () => {
    const onOpen = vi.fn();
    const onAct = vi.fn();
    renderThemed(
      <CardGrid label="Things">
        <Card openLabel="Open one" onOpen={onOpen} actions={<button onClick={onAct}>More</button>}>
          One
        </Card>
      </CardGrid>,
    );
    expect(screen.getByRole("list", { name: "Things" })).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Open one" }));
    expect(onOpen).toHaveBeenCalledTimes(1);
    await userEvent.click(screen.getByRole("button", { name: "More" }));
    expect(onAct).toHaveBeenCalledTimes(1);
    expect(onOpen).toHaveBeenCalledTimes(1);
  });
});
