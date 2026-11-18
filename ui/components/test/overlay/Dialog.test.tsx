import { describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Button, Dialog } from "../../src";
import { colors } from "@pressroom/theme";
import { css, renderThemed } from "../support/render";

function Harness({ alert = false, spy = vi.fn() }: { alert?: boolean; spy?: (o: boolean) => void }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button onPress={() => setOpen(true)}>Open</Button>
      <Dialog
        open={open}
        onOpenChange={(o) => { spy(o); setOpen(o); }}
        title="Rename"
        description="Pick a new name."
        alert={alert}
        actions={<Button onPress={() => setOpen(false)}>Cancel</Button>}
      >
        <input aria-label="Name" />
      </Dialog>
    </>
  );
}

describe("Dialog", () => {
  it("opens named, with focus inside, and closes on Escape returning focus", async () => {
    const user = userEvent.setup();
    renderThemed(<Harness />);
    await user.click(screen.getByRole("button", { name: "Open" }));
    const d = await screen.findByRole("dialog", { name: "Rename" });
    expect(d.textContent).toContain("Pick a new name.");
    await waitFor(() => expect(d.contains(document.activeElement)).toBe(true));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "Open" })));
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
});
