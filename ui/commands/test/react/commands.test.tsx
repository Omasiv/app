import type React from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { CommandProvider, useCommandList, useCommands, type Command } from "../../src";

// jsdom isn't a Mac, so $mod is Ctrl here. Browsers always set `code`; tinykeys needs it.
const codeOf = (key: string) =>
  ({ "[": "BracketLeft", "]": "BracketRight", "\\": "Backslash" })[key] ??
  `Key${key.toUpperCase()}`;
const press = (
  key: string,
  init: KeyboardEventInit = {},
  target: Element | Document = document.body,
) => fireEvent.keyDown(target, { key, code: codeOf(key), ctrlKey: true, ...init });

function Ctx({ commands }: { commands: Command[] }) {
  useCommands(commands);
  return null;
}
function List() {
  return (
    <ul>
      {useCommandList().map((c) => (
        <li key={c.id}>{c.title}</li>
      ))}
    </ul>
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.resetModules();
});

describe("useCommands", () => {
  it("runs a shortcut while mounted, not after", () => {
    const run = vi.fn();
    const { rerender } = render(
      <CommandProvider>
        <Ctx commands={[{ id: "save", title: "Save", keys: "$mod+s", run }]} />
      </CommandProvider>,
    );
    press("s");
    expect(run).toHaveBeenCalledTimes(1);
    rerender(<CommandProvider>{null}</CommandProvider>);
    press("s");
    expect(run).toHaveBeenCalledTimes(1);
  });

  it("a newer context wins the keys; unmounting it gives them back", () => {
    const screenSave = vi.fn();
    const dialogSave = vi.fn();
    const ui = (dialog: boolean) => (
      <CommandProvider>
        <Ctx commands={[{ id: "save", title: "Save", keys: "$mod+s", run: screenSave }]} />
        {dialog && (
          <Ctx
            commands={[
              { id: "dialog-save", title: "Save dialog", keys: "$mod+s", run: dialogSave },
            ]}
          />
        )}
      </CommandProvider>
    );
    const { rerender } = render(ui(true));
    press("s");
    expect([screenSave.mock.calls.length, dialogSave.mock.calls.length]).toEqual([0, 1]);
    rerender(ui(false));
    press("s");
    expect([screenSave.mock.calls.length, dialogSave.mock.calls.length]).toEqual([1, 1]);
  });

  it("stays quiet while typing unless the command allows it", () => {
    const plain = vi.fn();
    const saving = vi.fn();
    render(
      <CommandProvider>
        <Ctx
          commands={[
            { id: "back", title: "Back", keys: "$mod+[", run: plain },
            { id: "save", title: "Save", keys: "$mod+s", allowInInputs: true, run: saving },
          ]}
        />
        <input aria-label="field" />
        <div aria-label="rich" contentEditable suppressContentEditableWarning>
          x
        </div>
      </CommandProvider>,
    );
    for (const el of [screen.getByLabelText("field"), screen.getByLabelText("rich")]) {
      el.focus();
      press("[", {}, el);
      press("s", {}, el);
    }
    expect(plain).not.toHaveBeenCalled();
    expect(saving).toHaveBeenCalledTimes(2);
  });

  it("leaves key presses that something else already handled", () => {
    const run = vi.fn();
    render(
      <CommandProvider>
        <Ctx commands={[{ id: "back", title: "Back", keys: "$mod+[", run }]} />
        <div data-testid="ed" />
      </CommandProvider>,
    );
    const ed = screen.getByTestId("ed");
    ed.addEventListener("keydown", (e) => e.preventDefault());
    press("[", {}, ed);
    expect(run).not.toHaveBeenCalled();
  });

  it("prevents the browser default for a matched shortcut", () => {
    render(
      <CommandProvider>
        <Ctx commands={[{ id: "save", title: "Save", keys: "$mod+s", run: () => {} }]} />
      </CommandProvider>,
    );
    expect(press("s")).toBe(false); // fireEvent returns false when preventDefault was called
  });

  it("a fallback with preventDefault: false runs but leaves the event for an open dialog", () => {
    const run = vi.fn();
    render(
      <CommandProvider>
        <Ctx
          commands={[{ id: "close", title: "Close", keys: "Escape", preventDefault: false, run }]}
        />
      </CommandProvider>,
    );
    // fireEvent returns false only when preventDefault was called.
    expect(press("Escape", { ctrlKey: false })).toBe(true);
    expect(run).toHaveBeenCalledTimes(1);
  });

  it("a fallback does not run when a document handler closed a layer on the same Escape", () => {
    const run = vi.fn();
    // A layer such as a Dismissable dialog: it handles Escape on the document, and it was added
    // after the command was registered, so its listener runs after the command's would.
    const layer = (e: KeyboardEvent) => {
      if (e.key === "Escape") e.preventDefault();
    };
    render(
      <CommandProvider>
        <Ctx
          commands={[{ id: "clear", title: "Clear", keys: "Escape", preventDefault: false, run }]}
        />
      </CommandProvider>,
    );
    document.addEventListener("keydown", layer);
    try {
      press("Escape", { ctrlKey: false });
      expect(run).not.toHaveBeenCalled();
    } finally {
      document.removeEventListener("keydown", layer);
    }
  });

  it("runs the latest closure without re-registering", () => {
    const calls: number[] = [];
    function Counter() {
      const [n, setN] = useState(0);
      useCommands([{ id: "log", title: "Log", keys: "$mod+l", run: () => void calls.push(n) }]);
      return <button onClick={() => setN((x) => x + 1)}>inc</button>;
    }
    render(
      <CommandProvider>
        <Counter />
        <List />
      </CommandProvider>,
    );
    act(() => screen.getByText("inc").click());
    act(() => screen.getByText("inc").click());
    press("l");
    expect(calls).toEqual([2]);
  });

  it("lists commands as contexts come and go", () => {
    const ui = (more: boolean) => (
      <CommandProvider>
        <Ctx commands={[{ id: "back", title: "Back", run: () => {} }]} />
        {more && <Ctx commands={[{ id: "save", title: "Save", run: () => {} }]} />}
        <List />
      </CommandProvider>
    );
    const { rerender } = render(ui(true));
    expect(screen.getAllByRole("listitem").map((l) => l.textContent)).toEqual(["Back", "Save"]);
    rerender(ui(false));
    expect(screen.getAllByRole("listitem").map((l) => l.textContent)).toEqual(["Back"]);
  });

  it("needs a provider", () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    expect(() => render(<Ctx commands={[]} />)).toThrow("useCommands needs a CommandProvider");
  });

  it("on macOS $mod is ⌘, not Ctrl", async () => {
    vi.stubGlobal("navigator", { ...navigator, platform: "MacIntel" });
    vi.resetModules();
    const m = await import("../../src");
    const run = vi.fn();
    function C() {
      m.useCommands([{ id: "save", title: "Save", keys: "$mod+s", run }]);
      return <span>{m.usePlatform()}</span>;
    }
    render(
      <m.CommandProvider>
        <C />
      </m.CommandProvider>,
    );
    expect(screen.getByText("mac")).toBeTruthy();
    press("s");
    expect(run).not.toHaveBeenCalled();
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", metaKey: true });
    expect(run).toHaveBeenCalledTimes(1);
  });
  it("an inner component wins over its parent even when both mount together", () => {
    const outer = vi.fn();
    const inner = vi.fn();
    function Parent({ children }: { children: React.ReactNode }) {
      useCommands([{ id: "close", title: "Close page", keys: "$mod+k", run: outer }]);
      return <>{children}</>;
    }
    render(
      <CommandProvider>
        <Parent>
          <Ctx
            commands={[{ id: "close-panel", title: "Close panel", keys: "$mod+k", run: inner }]}
          />
        </Parent>
      </CommandProvider>,
    );
    press("k");
    expect([outer.mock.calls.length, inner.mock.calls.length]).toEqual([0, 1]);
  });

  it("the list updates when only a command's group changes", () => {
    function Groups() {
      return (
        <ul>
          {useCommandList().map((c) => (
            <li key={c.id}>{c.group}</li>
          ))}
        </ul>
      );
    }
    const ui = (group: string) => (
      <CommandProvider>
        <Ctx commands={[{ id: "a", title: "A", group, run: () => {} }]} />
        <Groups />
      </CommandProvider>
    );
    const { rerender } = render(ui("Edit"));
    rerender(ui("View"));
    expect(screen.getByRole("listitem").textContent).toBe("View");
  });

  it("each command runs its own action even if two share an id", () => {
    const a = vi.fn();
    const b = vi.fn();
    render(
      <CommandProvider>
        <Ctx
          commands={[
            { id: "x", title: "A", keys: "$mod+a", run: a },
            { id: "x", title: "B", keys: "$mod+b", run: b },
          ]}
        />
      </CommandProvider>,
    );
    press("b");
    expect([a.mock.calls.length, b.mock.calls.length]).toEqual([0, 1]);
  });
});
