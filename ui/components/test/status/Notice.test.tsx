import { describe, expect, it } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { Button, Notice, Spinner } from "../../src";
import { renderThemed } from "../support/render";

describe("Notice", () => {
  it("info and warn are polite statuses, only errors interrupt as alerts", () => {
    renderThemed(
      <>
        <Notice kind="info" title="Fetching">
          Wait
        </Notice>
        <Notice kind="warn" title="No copy" />
        <Notice kind="error" title="Failed" />
      </>,
    );
    expect(screen.getAllByRole("status").map((a) => a.textContent)).toEqual([
      expect.stringContaining("Fetching"),
      expect.stringContaining("No copy"),
    ]);
    expect(screen.getAllByRole("alert").map((a) => a.textContent)).toEqual([
      expect.stringContaining("Failed"),
    ]);
  });
  it("renders actions inside the notice, after the message", () => {
    let pressed = 0;
    renderThemed(
      <Notice
        kind="warn"
        title="Changed"
        actions={<Button onPress={() => pressed++}>Compare</Button>}
      >
        on the site.
      </Notice>,
    );
    const notice = screen.getByRole("status");
    const btn = screen.getByRole("button", { name: "Compare" });
    expect(notice.contains(btn)).toBe(true);
    expect(notice.textContent).toMatch(/Changed.*on the site\..*Compare/);
    fireEvent.click(btn);
    expect(pressed).toBe(1);
  });
  it("an error notice with actions is still an alert", () => {
    renderThemed(<Notice kind="error" title="Failed" actions={<Button>Retry</Button>} />);
    expect(screen.getByRole("alert").contains(screen.getByRole("button", { name: "Retry" }))).toBe(
      true,
    );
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
