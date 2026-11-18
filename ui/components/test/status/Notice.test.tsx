import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { Notice, Spinner } from "../../src";
import { renderThemed } from "../support/render";

describe("Notice", () => {
  it("info and warn are polite statuses, only errors interrupt as alerts", () => {
    renderThemed(<><Notice kind="info" title="Fetching">Wait</Notice><Notice kind="warn" title="No copy" /><Notice kind="error" title="Failed" /></>);
    expect(screen.getAllByRole("status").map((a) => a.textContent)).toEqual([expect.stringContaining("Fetching"), expect.stringContaining("No copy")]);
    expect(screen.getAllByRole("alert").map((a) => a.textContent)).toEqual([expect.stringContaining("Failed")]);
  });
  it("busy shows a spinner", () => {
    renderThemed(<Notice kind="info" title="Fetching" busy />);
    expect(screen.getByRole("status", { name: "Loading" })).toBeTruthy();
  });
  it("Spinner takes a label", () => {
    renderThemed(<Spinner label="Syncing" />);
    expect(screen.getByRole("status", { name: "Syncing" })).toBeTruthy();
  });
});
