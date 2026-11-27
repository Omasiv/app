import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { CommandProvider } from "@pressroom/commands";
import { PaletteProvider } from "@pressroom/palette";
import { ThemeProvider } from "@pressroom/theme/web";
import { ToastProvider } from "@pressroom/components";
import type { PreferenceStore } from "@pressroom/theme";
import { PaletteSources } from "../../src/shell/PaletteSources";
import { ScratchpadCaptureProvider } from "../../src/notes/scratchpadCapture";
import { CaptureSessionProvider } from "../../src/notes/captureSession";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const preferenceStore: PreferenceStore = { get: () => "light", set: () => {} };

function renderPalette(go: (screen: unknown) => void) {
  const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
  render(
    <ThemeProvider store={preferenceStore}>
      <ToastProvider>
        <CommandProvider>
          <PaletteProvider>
            <ScratchpadCaptureProvider bridge={bridge}>
              <CaptureSessionProvider>
                <PaletteSources
                  bridge={bridge}
                  sites={[]}
                  siteId=""
                  collections={[]}
                  syncedAt={0}
                  go={go as never}
                  selectSite={() => {}}
                />
              </CaptureSessionProvider>
            </ScratchpadCaptureProvider>
          </PaletteProvider>
        </CommandProvider>
      </ToastProvider>
    </ThemeProvider>,
  );
}

function openPalette() {
  fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
}

describe("New map palette command", () => {
  it.each(["new map", "create map", "add map"])(
    "is listed for %s and opens the new-map dialog",
    async (query) => {
      const go = vi.fn();
      const user = userEvent.setup();
      renderPalette(go);
      openPalette();
      await user.type(screen.getByRole("combobox", { name: /search or run/i }), query);
      await user.click(await screen.findByRole("option", { name: /^New map/ }));
      // A command runs once the palette has closed, not on the click itself.
      await waitFor(() =>
        expect(go).toHaveBeenCalledWith({ kind: "library-maps", create: true }),
      );
    },
  );
});
