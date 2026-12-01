import { describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Button, Dialog } from "../../src";
import { colors } from "@omasiv/theme";
import { css, renderThemed } from "../support/render";

function Harness({
  alert = false,
  spy = vi.fn(),
  noField = false,
}: {
  alert?: boolean;
  spy?: (o: boolean) => void;
  noField?: boolean;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button onPress={() => setOpen(true)}>Open</Button>
      <Dialog
        open={open}
        onOpenChange={(o) => {
          spy(o);
          setOpen(o);
        }}
        title="Rename"
        description="Pick a new name."
        alert={alert}
        actions={<Button onPress={() => setOpen(false)}>Cancel</Button>}
      >
        {!noField && <input aria-label="Name" />}
      </Dialog>
    </>
  );
}

function TwoActions({ focusAction }: { focusAction: "first" | "last" }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button onPress={() => setOpen(true)}>Open</Button>
      <Dialog
        alert
        open={open}
        onOpenChange={setOpen}
        title="Discard this draft?"
        focusAction={focusAction}
        actions={
          <>
            <Button onPress={() => setOpen(false)}>Keep editing</Button>
            <Button variant="danger" onPress={() => setOpen(false)}>
              Discard
            </Button>
          </>
        }
      />
    </>
  );
}

describe("Dialog", () => {
  it("can focus a flow heading and restores focus when its owner unmounts it", async () => {
    function H() {
      const [open, setOpen] = useState(false);
      return (
        <>
          <Button onPress={() => setOpen(true)}>Start</Button>
          {open && (
            <Dialog open onOpenChange={setOpen} title="Flow" initialFocus="heading">
              <h2 tabIndex={-1}>First step</h2>
              <Button onPress={() => setOpen(false)}>Done</Button>
            </Dialog>
          )}
        </>
      );
    }
    renderThemed(<H />);
    await userEvent.click(screen.getByRole("button", { name: "Start" }));
    await waitFor(() => expect(document.activeElement).toBe(screen.getByText("First step")));
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("button", { name: "Start" })),
    );
  });
  it("opens named, with focus inside, and closes on Escape returning focus", async () => {
    const user = userEvent.setup();
    renderThemed(<Harness />);
    await user.click(screen.getByRole("button", { name: "Open" }));
    const d = await screen.findByRole("dialog", { name: "Rename" });
    expect(d.textContent).toContain("Pick a new name.");
    await waitFor(() => expect(d.contains(document.activeElement)).toBe(true));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("button", { name: "Open" })),
    );
  });
  it("an alert dialog with nothing to type starts on its first action (the safe one)", async () => {
    renderThemed(<Harness alert noField />);
    await userEvent.click(screen.getByRole("button", { name: "Open" }));
    const d = await screen.findByRole("alertdialog");
    await waitFor(() =>
      expect(document.activeElement).toBe(within(d).getByRole("button", { name: "Cancel" })),
    );
  });

  it("an alert can start on its last action instead (the one Enter confirms)", async () => {
    renderThemed(<TwoActions focusAction="last" />);
    await userEvent.click(screen.getByRole("button", { name: "Open" }));
    const d = await screen.findByRole("alertdialog");
    await waitFor(() =>
      expect(document.activeElement).toBe(within(d).getByRole("button", { name: "Discard" })),
    );
  });

  it("closes on a backdrop click", async () => {
    const user = userEvent.setup();
    const spy = vi.fn();
    renderThemed(<Harness spy={spy} />);
    await user.click(screen.getByRole("button", { name: "Open" }));
    await screen.findByRole("dialog");
    await user.click(screen.getByTestId("dialog-scrim"));
    expect(spy.mock.calls).toEqual([[false]]);
  });
  it("an alert dialog ignores the backdrop", async () => {
    const user = userEvent.setup();
    const spy = vi.fn();
    renderThemed(<Harness alert spy={spy} />);
    await user.click(screen.getByRole("button", { name: "Open" }));
    await screen.findByRole("alertdialog", { name: "Rename" });
    await user.click(screen.getByTestId("dialog-scrim"));
    expect(spy).not.toHaveBeenCalled();
    expect(screen.getByRole("alertdialog")).toBeTruthy();
  });
  it("dims with the scheme's scrim colour", async () => {
    const user = userEvent.setup();
    renderThemed(<Harness />, { scheme: "dark" });
    await user.click(screen.getByRole("button", { name: "Open" }));
    await screen.findByRole("dialog");
    expect(css(screen.getByTestId("dialog-scrim"), "background-color")).toBe(colors.dark.scrim);
  });
  it("a hidden title still names the dialog", async () => {
    renderThemed(
      <Dialog open onOpenChange={() => {}} title="Command palette" titleHidden>
        <input aria-label="q" />
      </Dialog>,
    );
    const d = await screen.findByRole("dialog", { name: "Command palette" });
    const t = within(d).getByText("Command palette");
    expect(css(t, "position")).toBe("absolute");
  });
  it("Escape closes only the topmost dialog: a dialog over the palette leaves the palette open", async () => {
    const user = userEvent.setup();
    function H() {
      const [over, setOver] = useState(false);
      return (
        <Dialog open onOpenChange={() => {}} title="Command palette" titleHidden>
          <Button onPress={() => setOver(true)}>Ask</Button>
          <Dialog open={over} alert onOpenChange={setOver} title="Sure?" />
        </Dialog>
      );
    }
    renderThemed(<H />);
    await user.click(await screen.findByRole("button", { name: "Ask" }));
    await screen.findByRole("alertdialog", { name: "Sure?" });
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(screen.getByRole("dialog", { name: "Command palette" })).toBeTruthy();
  });
  it("onClosed runs once it has closed and focus is back", async () => {
    const user = userEvent.setup();
    const seen: [boolean, string][] = [];
    function H() {
      const [open, setOpen] = useState(false);
      return (
        <>
          <Button onPress={() => setOpen(true)}>Open</Button>
          <Dialog
            open={open}
            onOpenChange={setOpen}
            title="T"
            onClosed={() =>
              seen.push([
                screen.queryByRole("dialog") === null,
                document.activeElement?.textContent ?? "",
              ])
            }
          >
            <input aria-label="x" />
          </Dialog>
        </>
      );
    }
    renderThemed(<H />);
    await user.click(screen.getByRole("button", { name: "Open" }));
    await screen.findByRole("dialog");
    await user.keyboard("{Escape}");
    await waitFor(() => expect(seen).toEqual([[true, "Open"]]));
  });

  it("full size fills the window and draws no padding, so its content lays itself out", async () => {
    const pad = (el: HTMLElement) => el.className.split(" ").filter((c) => c.startsWith("_p-"));
    const plain = renderThemed(
      <Dialog open onOpenChange={() => {}} title="Rename">
        <div>Form</div>
      </Dialog>,
    );
    const base = await screen.findByRole("dialog", { name: "Rename" });
    const basePad = pad(base);
    expect(base.className).not.toMatch(/ _h-/);
    plain.unmount();
    renderThemed(
      <Dialog open onOpenChange={() => {}} size="full" titleHidden title="Edit photo.jpg">
        <div>Editor</div>
      </Dialog>,
    );
    const d = await screen.findByRole("dialog", { name: "Edit photo.jpg" });
    // A height of its own (a default dialog sizes to its content), and different padding.
    expect(d.style.height).toBe("94vh");
    expect(d.style.width).toBe("94vw");
    expect(pad(d)).not.toEqual(basePad);
  });
});

describe("Dialog scrolling", () => {
  it("scrolls only the body, keeping the title and actions outside it", async () => {
    renderThemed(
      <Dialog open onOpenChange={() => {}} title="Long source" actions={<Button>Done</Button>}>
        <pre>{"line\n".repeat(200)}</pre>
      </Dialog>,
    );
    const dialog = await screen.findByRole("dialog", { name: "Long source" });
    const body = dialog.querySelector<HTMLElement>("[data-dialog-body]")!;
    expect(parseFloat(getComputedStyle(dialog).maxHeight)).toBeCloseTo(window.innerHeight * 0.9);
    expect(getComputedStyle(body).overflow).toBe("scroll");
    expect(body.contains(within(dialog).getByText("Long source"))).toBe(false);
    expect(body.contains(within(dialog).getByRole("button", { name: "Done" }))).toBe(false);
    expect(body.querySelector("pre")!.textContent).toBe("line\n".repeat(200));
  });
});
