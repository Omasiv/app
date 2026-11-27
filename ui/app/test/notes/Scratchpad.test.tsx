import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { Scratchpad } from "../../src/notes/Scratchpad";
import { ScratchpadCaptureProvider } from "../../src/notes/scratchpadCapture";

function renderScratchpad(
  bridge: ReturnType<typeof createFakeBridge>,
  onOpen: (id: string) => void,
) {
  return renderScreen(
    <ScratchpadCaptureProvider bridge={bridge}>
      <Scratchpad bridge={bridge} onOpen={onOpen} />
    </ScratchpadCaptureProvider>,
  );
}

describe("Scratchpad", () => {
  it("opens focused at the writable end and keeps the purpose helper outside the body", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const user = userEvent.setup();
    renderScratchpad(bridge, () => {});
    const editor = await screen.findByRole("textbox", { name: /body/i });
    expect(document.activeElement).toBe(editor);
    expect(screen.getByText(/rough notes and fragments/i)).toBeTruthy();
    await user.keyboard("first line");
    expect(editor.textContent).toContain("first line");
  });

  it("adds a writable blank line at the end when reopening a nonempty pad", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    await bridge.saveScratchpad("", "last line");
    renderScratchpad(bridge, () => {});
    const editor = await screen.findByRole("textbox", { name: /body/i });
    expect(document.activeElement).toBe(editor);
    await waitFor(async () => expect((await bridge.getScratchpad()).body).toBe("last line\n"));
  });

  it("extracts the exact selection into a note and retains the rest", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScratchpad(bridge, onOpen);
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.click(editor);
    await user.type(editor, "keep this extract me");
    await user.keyboard("{Control>}{End}{/Control}{Shift>}{Control>}{ArrowLeft}{/Control}{/Shift}");
    await user.click(screen.getByRole("button", { name: "Extract selection" }));
    const dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    expect(within(dialog).getByText("me")).toBeTruthy();
    await user.click(within(dialog).getByRole("button", { name: "Extract" }));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith(expect.any(String)));
    const scratchpad = await bridge.getScratchpad();
    expect(scratchpad.body).toContain("keep this extract ");
    expect(scratchpad.body).toContain("Extracted notes");
    expect(scratchpad.body).toContain("keep this extract me");
    expect((await bridge.getNote(onOpen.mock.calls[0]![0] as string)).body).toBe("me");
  });

  it("does not mutate the scratchpad when extraction fails", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const fail = vi
      .spyOn(bridge, "tryExtractScratchpad")
      .mockRejectedValueOnce(new Error("conflict"));
    renderScratchpad(bridge, () => {});
    const editor = await screen.findByRole("textbox", { name: /body/i });
    const user = userEvent.setup();
    await user.click(editor);
    await user.type(editor, "selection");
    await user.keyboard("{Control>}a{/Control}");
    await user.click(screen.getByRole("button", { name: "Extract selection" }));
    const dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    await user.click(within(dialog).getByRole("button", { name: "Extract" }));
    expect(await screen.findByText("conflict")).toBeTruthy();
    expect(fail).toHaveBeenCalledTimes(1);
    expect((await bridge.getScratchpad()).body).toBe("selection");
  });

  it("reuses the same operation ID after the server committed but the response was lost", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const extract = bridge.extractScratchpad.bind(bridge);
    const call = vi
      .spyOn(bridge, "tryExtractScratchpad")
      .mockImplementationOnce(async (input) => {
        await extract(input);
        throw new Error("response lost");
      })
      .mockImplementation(async (input) => {
        const extraction = await extract(input);
        return { extraction, scratchpad: extraction.scratchpad, rejected: false, error: "" };
      });
    const user = userEvent.setup();
    renderScratchpad(bridge, () => {});
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.click(editor);
    await user.type(editor, "retry passage");
    await user.keyboard("{Control>}a{/Control}");
    await user.click(screen.getByRole("button", { name: "Extract selection" }));
    let dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    await user.click(within(dialog).getByRole("button", { name: "Extract" }));
    expect(await screen.findByText("response lost")).toBeTruthy();
    dialog = screen.getByRole("dialog", { name: "Extract a note" });
    await user.click(within(dialog).getByRole("button", { name: "Extract" }));
    await waitFor(() => expect(call).toHaveBeenCalledTimes(2));
    expect(call.mock.calls[1]![0].operationID).toBe(call.mock.calls[0]![0].operationID);
    expect((await bridge.listNotes()).notes).toHaveLength(1);
  });
});
