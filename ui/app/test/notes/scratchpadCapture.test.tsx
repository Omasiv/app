import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { useState } from "react";
import type { Bridge } from "@pressroom/bridge";
import { Scratchpad } from "../../src/notes/Scratchpad";
import { ScratchpadCaptureProvider, useScratchpadCapture } from "../../src/notes/scratchpadCapture";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

function AppendControl() {
  const { append } = useScratchpadCapture();
  const [status, setStatus] = useState("");
  return (
    <>
      <button
        onClick={() => {
          setStatus("pending");
          void append("captured text").then(
            () => setStatus("saved"),
            (e) => setStatus(e instanceof Error ? e.message : String(e)),
          );
        }}
      >
        Append capture
      </button>
      <span role="status">{status}</span>
    </>
  );
}

function ScratchpadHost({ bridge }: { bridge: Bridge }) {
  return (
    <ScratchpadCaptureProvider bridge={bridge}>
      <AppendControl />
      <Scratchpad bridge={bridge} onOpen={() => {}} />
    </ScratchpadCaptureProvider>
  );
}

describe("scratchpad capture appender", () => {
  it("flushes mounted unsaved typing before appending and saving the capture", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const user = userEvent.setup();
    renderScreen(<ScratchpadHost bridge={bridge} />);
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "unsaved scratchpad text");
    await user.click(screen.getByRole("button", { name: "Append capture" }));
    await waitFor(async () =>
      expect((await bridge.getScratchpad()).body).toBe(
        "unsaved scratchpad text\n\ncaptured text\n",
      ),
    );
    expect(screen.getByText("saved", { exact: true })).toBeTruthy();
  });

  it("waits for extraction outcome and refuses to append while an uncertain operation is pinned", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    let reject!: (reason: Error) => void;
    vi.spyOn(bridge, "tryExtractScratchpad").mockImplementation(
      () => new Promise((_, fail) => (reject = fail)),
    );
    const user = userEvent.setup();
    renderScreen(<ScratchpadHost bridge={bridge} />);
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "select this");
    await user.keyboard("{Control>}a{/Control}");
    await user.click(screen.getByRole("button", { name: "Extract selection" }));
    const dialog = await screen.findByRole("dialog", { name: "Extract a note" });
    await user.click(screen.getByRole("button", { name: "Extract" }));
    await waitFor(() => expect(reject).toBeTypeOf("function"));
    fireEvent.click(screen.getByRole("button", { name: "Append capture" }));
    expect(screen.getByText("pending", { exact: true })).toBeTruthy();
    expect((await bridge.getScratchpad()).body).not.toContain("captured text");
    reject(new Error("response lost"));
    expect(await screen.findByText("response lost")).toBeTruthy();
    await waitFor(() => expect(screen.getByText(/pending extraction/i)).toBeTruthy());
    expect((await bridge.getScratchpad()).body).not.toContain("captured text");
    expect(screen.getByRole("dialog", { name: "Extract a note" })).toBe(dialog);
  });

  it("uses the fetched revision for unmounted writes and preserves a newer remote body", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const getScratchpad = bridge.getScratchpad.bind(bridge);
    const stale = await getScratchpad();
    await bridge.saveScratchpad(stale.revision, "newer remote body");
    vi.spyOn(bridge, "getScratchpad").mockResolvedValue(stale);
    renderScreen(
      <ScratchpadCaptureProvider bridge={bridge}>
        <AppendControl />
      </ScratchpadCaptureProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Append capture" }));
    await waitFor(() =>
      expect(screen.getByRole("status").textContent).toMatch(/changed elsewhere/i),
    );
    expect((await getScratchpad()).body).toBe("newer remote body");
  });
});
