import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {
  DirtyProvider,
  WindowCloseGuard,
  useDirty,
  useDirtyGuard,
  type DirtySource,
} from "../../src/shell/dirty";
import { SaveContext, useHeaderSave } from "../../src/settings/headerSave";

function Screen({ id, source }: { id: string; source: DirtySource }) {
  useDirtyGuard(id, source);
  return null;
}
function Leave({ go, what, onCancel }: { go(): void; what?: string; onCancel?(): void }) {
  const { confirmIfDirty, anyDirty } = useDirty();
  return (
    <button type="button" onClick={() => confirmIfDirty(go, what, onCancel)}>
      {anyDirty ? "leave (dirty)" : "leave"}
    </button>
  );
}

describe("dirty guard", () => {
  it("does nothing, and asks nothing, when no screen has unsaved work", async () => {
    const go = vi.fn();
    render(
      <DirtyProvider>
        <Screen id="a" source={{ dirty: false }} />
        <Leave go={go} />
      </DirtyProvider>,
    );
    await userEvent.setup().click(screen.getByRole("button", { name: "leave" }));
    expect(go).toHaveBeenCalledOnce();
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });

  it("works with no provider at all: nothing is guarded", async () => {
    const go = vi.fn();
    render(
      <>
        <Screen id="a" source={{ dirty: true }} />
        <Leave go={go} />
      </>,
    );
    await userEvent.setup().click(screen.getByRole("button", { name: "leave" }));
    expect(go).toHaveBeenCalledOnce();
  });

  it("asks, naming the work and what is about to happen; Cancel does nothing and says so", async () => {
    const go = vi.fn();
    const cancelled = vi.fn();
    render(
      <DirtyProvider>
        <Screen id="a" source={{ dirty: true, label: "Hello" }} />
        <Leave go={go} what="Remove this site" onCancel={cancelled} />
      </DirtyProvider>,
    );
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /leave/ }));
    const dialog = screen.getByRole("alertdialog");
    expect(dialog.textContent).toMatch(/Unsaved changes in Hello/);
    expect(dialog.textContent).toMatch(/Remove this site now\?/);
    await user.click(within(dialog).getByRole("button", { name: "Stay here" }));
    expect(go).not.toHaveBeenCalled();
    expect(cancelled).toHaveBeenCalledOnce();
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });

  it("Discard goes on without saving", async () => {
    const go = vi.fn();
    const save = vi.fn(async () => true);
    render(
      <DirtyProvider>
        <Screen id="a" source={{ dirty: true, save }} />
        <Leave go={go} />
      </DirtyProvider>,
    );
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /leave/ }));
    await user.click(screen.getByRole("button", { name: "Discard" }));
    expect(go).toHaveBeenCalledOnce();
    expect(save).not.toHaveBeenCalled();
  });

  it("Save draft saves every screen with unsaved work, then goes on", async () => {
    const go = vi.fn();
    const a = vi.fn(async () => true);
    const b = vi.fn(async () => true);
    render(
      <DirtyProvider>
        <Screen id="a" source={{ dirty: true, save: a }} />
        <Screen id="b" source={{ dirty: true, save: b }} />
        <Screen id="c" source={{ dirty: false, save: vi.fn() }} />
        <Leave go={go} />
      </DirtyProvider>,
    );
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /leave/ }));
    await user.click(screen.getByRole("button", { name: "Save draft" }));
    await vi.waitFor(() => expect(go).toHaveBeenCalledOnce());
    expect(a).toHaveBeenCalledOnce();
    expect(b).toHaveBeenCalledOnce();
  });

  it("if one save fails nothing is left and the dialog stays, saying so", async () => {
    const go = vi.fn();
    render(
      <DirtyProvider>
        <Screen id="a" source={{ dirty: true, save: async () => true }} />
        <Screen id="b" source={{ dirty: true, save: async () => false }} />
        <Leave go={go} />
      </DirtyProvider>,
    );
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /leave/ }));
    await user.click(screen.getByRole("button", { name: "Save draft" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/could not be saved/);
    expect(go).not.toHaveBeenCalled();
    expect(screen.getByRole("alertdialog")).toBeTruthy();
  });

  it("work that can only be discarded hides Save draft", async () => {
    render(
      <DirtyProvider>
        <Screen id="a" source={{ dirty: true }} />
        <Leave go={() => {}} />
      </DirtyProvider>,
    );
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /leave/ }));
    expect(screen.queryByRole("button", { name: "Save draft" })).toBeNull();
    expect(screen.getByRole("button", { name: "Discard" })).toBeTruthy();
  });

  it("a screen that goes away, or becomes clean, stops being asked about", async () => {
    function Host() {
      const [shown, setShown] = useState(true);
      return (
        <>
          {shown && <Screen id="a" source={{ dirty: true }} />}
          <button type="button" onClick={() => setShown(false)}>
            close it
          </button>
          <Leave go={() => {}} />
        </>
      );
    }
    render(
      <DirtyProvider>
        <Host />
      </DirtyProvider>,
    );
    const user = userEvent.setup();
    expect(screen.getByRole("button", { name: "leave (dirty)" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "close it" }));
    expect(screen.getByRole("button", { name: "leave" })).toBeTruthy();
  });

  it("reports whether anything is unsaved, for the old navigation flag", () => {
    const seen: boolean[] = [];
    const { rerender } = render(
      <DirtyProvider onChange={(d) => seen.push(d)}>
        <Screen id="a" source={{ dirty: false }} />
      </DirtyProvider>,
    );
    rerender(
      <DirtyProvider onChange={(d) => seen.push(d)}>
        <Screen id="a" source={{ dirty: true }} />
      </DirtyProvider>,
    );
    expect(seen.at(-1)).toBe(true);
    rerender(
      <DirtyProvider onChange={(d) => seen.push(d)}>
        <Screen id="a" source={{ dirty: false }} />
      </DirtyProvider>,
    );
    expect(seen.at(-1)).toBe(false);
  });

  it("a settings tab's header save also guards it, and its Save draft runs that save", async () => {
    const save = vi.fn();
    function Tab() {
      const [dirty, setDirty] = useState(true);
      useHeaderSave({
        dirty,
        busy: false,
        save: () => {
          save();
          setDirty(false);
        },
      });
      return null;
    }
    const go = vi.fn();
    render(
      <DirtyProvider>
        <SaveContext.Provider value={() => {}}>
          <Tab />
        </SaveContext.Provider>
        <Leave go={go} />
      </DirtyProvider>,
    );
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /leave/ }));
    expect(screen.getByRole("alertdialog").textContent).toMatch(/these settings/);
    await user.click(screen.getByRole("button", { name: "Save draft" }));
    await vi.waitFor(() => expect(go).toHaveBeenCalledOnce());
    expect(save).toHaveBeenCalledOnce();
  });
});

describe("window close", () => {
  function setup(dirty: boolean) {
    let ask: (quit: boolean) => void = () => {};
    const bridge = {
      setUnsavedChanges: vi.fn(),
      onCloseRequested: (cb: (quit: boolean) => void) => {
        ask = cb;
        return () => {};
      },
      confirmClose: vi.fn(),
    };
    const save = vi.fn(async () => true);
    render(
      <DirtyProvider>
        <Screen id="a" source={{ dirty, save }} />
        <WindowCloseGuard bridge={bridge} />
      </DirtyProvider>,
    );
    return { bridge, ask: (quit = false) => ask(quit), save };
  }

  it("tells the window whether something is unsaved", () => {
    const { bridge } = setup(true);
    expect(bridge.setUnsavedChanges).toHaveBeenLastCalledWith(true);
  });

  it("a close request asks first; Discard closes, Cancel does not", async () => {
    const { bridge, ask } = setup(true);
    const user = userEvent.setup();
    await vi.waitFor(() => expect(bridge.setUnsavedChanges).toHaveBeenCalledWith(true));
    ask();
    const dialog = await screen.findByRole("alertdialog");
    expect(dialog.textContent).toMatch(/Close omasiv/);
    await user.click(within(dialog).getByRole("button", { name: "Stay here" }));
    expect(bridge.confirmClose).not.toHaveBeenCalled();
    ask();
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Discard" }),
    );
    expect(bridge.confirmClose).toHaveBeenCalledOnce();
  });

  it("Save draft saves, then closes", async () => {
    const { bridge, ask, save } = setup(true);
    ask();
    await userEvent
      .setup()
      .click(
        within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Save draft" }),
      );
    await vi.waitFor(() => expect(bridge.confirmClose).toHaveBeenCalledOnce());
    expect(save).toHaveBeenCalledOnce();
  });

  it("a confirmed quit tells the shell to quit, not only to close", () => {
    const { bridge, ask } = setup(false);
    ask(true);
    expect(bridge.confirmClose).toHaveBeenCalledWith(true);
  });

  it("with nothing unsaved a close request just closes", () => {
    const { bridge, ask } = setup(false);
    ask();
    expect(bridge.confirmClose).toHaveBeenCalledOnce();
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });
});
