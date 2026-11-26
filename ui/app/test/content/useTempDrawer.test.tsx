import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { useTempDrawer } from "../../src/content/useTempDrawer";

afterEach(() => vi.unstubAllGlobals());

function Harness({ close, open = true }: { close(): void; open?: boolean }) {
  useTempDrawer(open, close);
  return (
    <>
      <button>Page</button>
      {["pr-fields", "pr-inspector", "pr-header", "pr-foot-pills"].map((name) => (
        <div key={name} className={name}>
          <button>{name}</button>
        </div>
      ))}
      <div role="dialog">
        <button>Dialog action</button>
      </div>
      <div role="menu">
        <button>Menu action</button>
      </div>
    </>
  );
}

test("narrow drawers close on the page but allow their controls and floating actions", () => {
  vi.stubGlobal("matchMedia", () => ({
    matches: true,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    addListener: vi.fn(),
    removeListener: vi.fn(),
  }));
  const close = vi.fn();
  const view = render(<Harness close={close} />);
  for (const label of [
    "pr-fields",
    "pr-inspector",
    "pr-header",
    "pr-foot-pills",
    "Dialog action",
    "Menu action",
  ])
    fireEvent.pointerDown(screen.getByRole("button", { name: label }));
  expect(close).not.toHaveBeenCalled();
  fireEvent.pointerDown(screen.getByRole("button", { name: "Page" }));
  expect(close).toHaveBeenCalledTimes(1);
  view.rerender(<Harness close={close} open={false} />);
  fireEvent.pointerDown(screen.getByRole("button", { name: "Page" }));
  expect(close).toHaveBeenCalledTimes(1);
});

test("wide drawers stay open on page clicks", () => {
  vi.stubGlobal("matchMedia", () => ({
    matches: false,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    addListener: vi.fn(),
    removeListener: vi.fn(),
  }));
  const close = vi.fn();
  render(<Harness close={close} />);
  fireEvent.pointerDown(screen.getByRole("button", { name: "Page" }));
  expect(close).not.toHaveBeenCalled();
});
