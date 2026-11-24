import { describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Button, Sheet } from "../../src";
import { renderThemed } from "../support/render";

function Harness({ modal, spy = vi.fn() }: { modal?: boolean; spy?: (o: boolean) => void }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button onPress={() => setOpen(true)}>Open</Button>
      <Button onPress={() => spy(true)}>Outside</Button>
      <Sheet
        open={open}
        modal={modal}
        onOpenChange={(o) => {
          spy(o);
          setOpen(o);
        }}
        title="Edit posts"
        description="content/posts"
        hint="Saving commits it."
        actions={<Button onPress={() => setOpen(false)}>Done</Button>}
      >
        <input aria-label="Name" />
      </Sheet>
    </>
  );
}

describe("Sheet", () => {
  it("opens as a named dialog with its body, hint and actions", async () => {
    renderThemed(<Harness />);
    await userEvent.click(screen.getByRole("button", { name: "Open" }));
    const d = await screen.findByRole("dialog", { name: "Edit posts" });
    expect(d.textContent).toContain("content/posts");
    expect(d.textContent).toContain("Saving commits it.");
    expect(screen.getByLabelText("Name")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("closes on Escape and on its Close button", async () => {
    const spy = vi.fn();
    renderThemed(<Harness spy={spy} />);
    await userEvent.click(screen.getByRole("button", { name: "Open" }));
    await screen.findByRole("dialog");
    await userEvent.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(spy).toHaveBeenLastCalledWith(false);
    await userEvent.click(screen.getByRole("button", { name: "Open" }));
    await userEvent.click(await screen.findByRole("button", { name: "Close" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("non-modal: the page stays usable and a click outside doesn't close it", async () => {
    const spy = vi.fn();
    renderThemed(<Harness modal={false} spy={spy} />);
    await userEvent.click(screen.getByRole("button", { name: "Open" }));
    await screen.findByRole("dialog");
    expect(screen.queryByTestId("sheet-scrim")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Outside" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(spy).not.toHaveBeenCalledWith(false);
  });
});
