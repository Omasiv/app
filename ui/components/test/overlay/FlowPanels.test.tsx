import { useRef, useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Button, DockedPanel, PickerNavigation, StepFlow } from "../../src";
import { renderThemed } from "../support/render";

describe("flow panels", () => {
  it("keeps a docked panel inline and the surrounding page usable", async () => {
    const click = vi.fn();
    renderThemed(
      <div data-testid="page">
        <Button onPress={click}>Outside</Button>
        <DockedPanel label="Details">
          <Button>Inside</Button>
        </DockedPanel>
      </div>,
    );
    const panel = screen.getByRole("complementary", { name: "Details" });
    expect(screen.getByTestId("page").contains(panel)).toBe(true);
    expect(screen.queryByRole("dialog")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Outside" }));
    expect(click).toHaveBeenCalledOnce();
  });
  it("focuses each flow step and consumes Escape only when back is available", async () => {
    const outer = vi.fn();
    function H() {
      const [step, setStep] = useState(1);
      return (
        <div onKeyDown={outer}>
          <StepFlow step={step} onBack={() => setStep(0)} backEnabled={step > 0}>
            <h2 key={step} tabIndex={-1}>
              Step {step}
            </h2>
          </StepFlow>
        </div>
      );
    }
    renderThemed(<H />);
    expect(document.activeElement).toBe(screen.getByText("Step 1"));
    await userEvent.keyboard("{Escape}");
    expect(document.activeElement).toBe(screen.getByText("Step 0"));
    expect(outer).not.toHaveBeenCalled();
    await userEvent.keyboard("{Escape}");
    expect(outer).toHaveBeenCalledOnce();
  });
  it("navigates picker modes without stealing native copy arrows and restores search on back", async () => {
    const activate = vi.fn();
    function H() {
      const [detail, setDetail] = useState(false);
      const [active, setActive] = useState(0);
      const search = useRef<HTMLInputElement>(null);
      const copy = useRef<HTMLTextAreaElement>(null);
      return (
        <PickerNavigation
          mode={detail ? "detail" : "list"}
          count={2}
          active={active}
          onActiveChange={setActive}
          searchRef={search}
          copyRef={copy}
          onBack={() => setDetail(false)}
          onActivate={(kind) => {
            activate(kind, active);
            if (kind === "detail") setDetail(true);
          }}
        >
          {detail ? (
            <textarea ref={copy} aria-label="Copy" defaultValue="text" />
          ) : (
            <input ref={search} autoFocus aria-label="Search" />
          )}
        </PickerNavigation>
      );
    }
    renderThemed(<H />);
    await userEvent.keyboard("{ArrowDown}{Shift>}{Enter}{/Shift}{Tab}");
    expect(activate.mock.calls).toEqual([
      ["alternate", 1],
      ["detail", 1],
    ]);
    const copy = screen.getByRole("textbox", { name: "Copy" });
    await userEvent.click(copy);
    await userEvent.keyboard("{ArrowUp}{Control>}{Enter}{/Control}{Escape}");
    expect(activate).toHaveBeenLastCalledWith("selection", 1);
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Search" }));
  });
});
