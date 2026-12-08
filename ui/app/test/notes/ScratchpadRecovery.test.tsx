import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

vi.mock("@omasiv/editor", () => ({
  MarkdownEditor: ({
    value,
    onChange,
    onSelection,
  }: {
    value: string;
    onChange(value: string): void;
    onSelection(selection: { from: number; to: number; text: string }): void;
  }) => (
    <textarea
      aria-label="Body"
      value={value}
      onChange={(event) => {
        const body = event.target.value;
        onChange(body);
        onSelection({ from: 0, to: body.length, text: body });
      }}
    />
  ),
  Preview: () => null,
  ENTRY_PLACEHOLDER: { start: "Start writing", help: "Type / for options" },
}));

import { Scratchpad } from "../../src/notes/Scratchpad";
import { ScratchpadCaptureProvider } from "../../src/notes/scratchpadCapture";

describe("Scratchpad extraction recovery", () => {
  it("releases a definite validation rejection so corrected text autosaves and starts a fresh operation", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const extract = bridge.extractScratchpad.bind(bridge);
    const attempt = vi
      .spyOn(bridge, "tryExtractScratchpad")
      .mockImplementationOnce(async () => ({
        extraction: { note: {} as never, scratchpad: {} as never },
        scratchpad: await bridge.getScratchpad(),
        rejected: true,
        error: "close the code fence before extracting",
      }))
      .mockImplementation(async (input) => {
        const extraction = await extract(input);
        return { extraction, scratchpad: extraction.scratchpad, rejected: false, error: "" };
      });
    renderScreen(
      <ScratchpadCaptureProvider bridge={bridge}>
        <Scratchpad bridge={bridge} onOpen={() => {}} />
      </ScratchpadCaptureProvider>,
    );
    const editor = await screen.findByRole("textbox", { name: "Body" });
    const unclosed = "Before\n```ts\nopen";
    fireEvent.change(editor, { target: { value: unclosed } });
    fireEvent.click(screen.getByRole("button", { name: "Extract selection" }));
    let dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Extract" }));
    expect(await screen.findByText("close the code fence before extracting")).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() =>
      expect(screen.queryByRole("dialog", { name: "Extract a note" })).toBeNull(),
    );

    const corrected = `${unclosed}\n\`\`\`\n`;
    fireEvent.change(editor, { target: { value: corrected } });
    await waitFor(async () => expect((await bridge.getScratchpad()).body).toBe(corrected), {
      timeout: 2000,
    });
    fireEvent.click(screen.getByRole("button", { name: "Extract selection" }));
    dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Extract" }));
    await waitFor(() => expect(attempt).toHaveBeenCalledTimes(2));
    expect(attempt.mock.calls[1]![0].operationID).not.toBe(attempt.mock.calls[0]![0].operationID);
    expect(attempt.mock.calls[1]![0].body).toBe(corrected);
    await waitFor(async () => expect((await bridge.listNotes()).notes).toHaveLength(1));
  });

  it("flushes typing made while extraction is pending before route navigation", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const extract = bridge.extractScratchpad.bind(bridge);
    let release!: () => void;
    vi.spyOn(bridge, "tryExtractScratchpad").mockImplementation(
      (input) =>
        new Promise((resolve, reject) => {
          release = () => {
            void extract(input).then(
              (extraction) =>
                resolve({
                  extraction,
                  scratchpad: extraction.scratchpad,
                  rejected: false,
                  error: "",
                }),
              reject,
            );
          };
        }),
    );
    function Host() {
      const [show, setShow] = useState(true);
      return show ? (
        <Scratchpad bridge={bridge} onOpen={() => setShow(false)} />
      ) : (
        <p>note opened</p>
      );
    }
    renderScreen(
      <ScratchpadCaptureProvider bridge={bridge}>
        <Host />
      </ScratchpadCaptureProvider>,
    );
    const editor = await screen.findByRole("textbox", { name: "Body" });
    fireEvent.change(editor, { target: { value: "extract this" } });
    await screen.findByRole("button", { name: "Extract selection" });
    fireEvent.click(screen.getByRole("button", { name: "Extract selection" }));
    const dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Extract" }));
    await waitFor(() => expect(release).toBeTypeOf("function"));
    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() =>
      expect(screen.queryByRole("dialog", { name: "Extract a note" })).toBeNull(),
    );
    fireEvent.change(editor, { target: { value: "extract this typing" } });
    await act(async () => release());
    expect(await screen.findByText("note opened")).toBeTruthy();
    expect((await bridge.getScratchpad()).body).toContain("extract this typing");
  });

  it("replays the committed operation before saving typing after a lost response", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const extract = bridge.extractScratchpad.bind(bridge);
    let committed!: () => void;
    let loseResponse!: () => void;
    const committedPromise = new Promise<void>((resolve) => {
      committed = resolve;
    });
    const lostPromise = new Promise<void>((resolve) => {
      loseResponse = resolve;
    });
    const call = vi
      .spyOn(bridge, "tryExtractScratchpad")
      .mockImplementationOnce(async (input) => {
        await extract(input);
        committed();
        await lostPromise;
        throw new Error("response lost");
      })
      .mockImplementation(async (input) => ({
        extraction: await extract(input),
        scratchpad: await bridge.getScratchpad(),
        rejected: false,
        error: "",
      }));
    renderScreen(
      <ScratchpadCaptureProvider bridge={bridge}>
        <Scratchpad bridge={bridge} onOpen={() => {}} />
      </ScratchpadCaptureProvider>,
    );
    const editor = await screen.findByRole("textbox", { name: "Body" });
    fireEvent.change(editor, { target: { value: "retry passage" } });
    fireEvent.click(screen.getByRole("button", { name: "Extract selection" }));
    let dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Extract" }));
    await committedPromise;
    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() =>
      expect(screen.queryByRole("dialog", { name: "Extract a note" })).toBeNull(),
    );
    fireEvent.change(editor, { target: { value: "retry passage typing" } });
    loseResponse();
    expect(await screen.findByText("response lost")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Extract selection" }));
    dialog = screen.getByRole("dialog", { name: "Extract a note" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Extract" }));
    await waitFor(() => expect(call).toHaveBeenCalledTimes(2));
    expect(call.mock.calls[1]![0].operationID).toBe(call.mock.calls[0]![0].operationID);
    expect((await bridge.listNotes()).notes).toHaveLength(1);
    expect((await bridge.getScratchpad()).body).toContain("retry passage typing");
  });
});
