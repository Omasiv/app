import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { CommandProvider } from "@omasiv/commands";
import { PaletteProvider } from "@omasiv/palette";
import { ThemeProvider } from "@omasiv/theme/web";
import { ToastProvider } from "@omasiv/components";
import type { PreferenceStore } from "@omasiv/theme";
import { MemoryRouter, Route, Routes, useNavigate } from "react-router";
import { PaletteSources } from "../../src/shell/PaletteSources";
import { ScratchpadCaptureProvider } from "../../src/notes/scratchpadCapture";
import { CaptureSessionProvider } from "../../src/notes/captureSession";
import { useCaptureSession } from "../../src/notes/captureSession";
import { useNav } from "../../src/shell/useNav";
import type { Screen } from "../../src/shell/nav";
import { Scratchpad } from "../../src/notes/Scratchpad";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const preferenceStore: PreferenceStore = { get: () => "light", set: () => {} };

function openPalette() {
  fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
}

function renderCapture(bridge: ReturnType<typeof createFakeBridge>, go = vi.fn()) {
  render(
    <ThemeProvider store={preferenceStore}>
      <ToastProvider>
        <CommandProvider>
          <PaletteProvider>
            <ScratchpadCaptureProvider bridge={bridge}>
              <CaptureSessionProvider>
                <p>Current route stays here</p>
                <PaletteSources
                  bridge={bridge}
                  sites={[]}
                  siteId=""
                  collections={[]}
                  syncedAt={0}
                  go={go}
                  selectSite={() => {}}
                />
              </CaptureSessionProvider>
            </ScratchpadCaptureProvider>
          </PaletteProvider>
        </CommandProvider>
      </ToastProvider>
    </ThemeProvider>,
  );
  return go;
}

function SitePaletteRoute({
  bridge,
  onNavigate,
}: {
  bridge: ReturnType<typeof createFakeBridge>;
  onNavigate(screen: Screen): void;
}) {
  const [nav, dispatch] = useNav();
  const go = (screen: Screen) => {
    onNavigate(screen);
    dispatch({ type: "go", screen });
  };
  return (
    <PaletteProvider>
      <ScratchpadCaptureProvider bridge={bridge}>
        <CaptureSessionProvider>
          <p>Sites route</p>
          <PaletteSources
            bridge={bridge}
            sites={[]}
            siteId={nav.screen.kind === "overview" ? nav.screen.siteId : ""}
            collections={[]}
            syncedAt={0}
            go={go}
            selectSite={() => {}}
          />
        </CaptureSessionProvider>
      </ScratchpadCaptureProvider>
    </PaletteProvider>
  );
}

function RemountablePaletteRoute({
  bridge,
  site,
}: {
  bridge: ReturnType<typeof createFakeBridge>;
  site: boolean;
}) {
  const navigate = useNavigate();
  const routeSources = (
    <PaletteSources
      bridge={bridge}
      sites={[
        {
          id: "demo",
          name: "Demo",
          host: "example.test",
          repoUrl: "https://example.test/demo.git",
          branch: "main",
          lastSync: "2026-11-27T00:00:00Z",
        },
      ]}
      siteId={site ? "demo" : ""}
      collections={[]}
      syncedAt={0}
      go={(screen) => navigate(screen.kind === "library-scratchpad" ? "/home" : "/site")}
      selectSite={() => navigate("/site")}
    />
  );
  return (
    <PaletteProvider>
      <ScratchpadCaptureProvider bridge={bridge}>
        {routeSources}
        <p>{site ? "Site route" : "Home route"}</p>
      </ScratchpadCaptureProvider>
    </PaletteProvider>
  );
}

function CaptureDiscardProbe({ onDiscard }: { onDiscard(discard: () => boolean): void }) {
  onDiscard(useCaptureSession().discard);
  return null;
}

describe("Library capture from the command palette", () => {
  it("creates a note in place and saves its title and Markdown body", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const go = renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    await user.type(
      await screen.findByRole("textbox", { name: "Note title" }),
      "Captured research",
    );
    await user.type(await screen.findByRole("textbox", { name: /body/i }), "A useful passage.");
    await user.click(screen.getByRole("button", { name: "Save note" }));
    await waitFor(async () => {
      const list = await bridge.listNotes();
      expect(list.notes).toHaveLength(1);
      const note = await bridge.getNote(list.notes[0]!.id);
      expect(note.title).toBe("Captured research");
      expect(note.body).toBe("A useful passage.");
    });
    expect(go).not.toHaveBeenCalled();
    expect(screen.getByText("Current route stays here")).toBeTruthy();
  });

  it("keeps an in-flight capture read-only across Escape and reopening without duplicate saves", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const create = bridge.createNote.bind(bridge);
    let started!: () => void;
    let release!: () => void;
    const startedPromise = new Promise<void>((resolve) => (started = resolve));
    const response = new Promise<void>((resolve) => (release = resolve));
    const createNote = vi.spyOn(bridge, "createNote").mockImplementation(async (input) => {
      const note = await create(input);
      started();
      await response;
      return note;
    });
    renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    await user.type(await screen.findByRole("textbox", { name: "Note title" }), "One capture");
    await user.type(await screen.findByRole("textbox", { name: /body/i }), "Only saved once");
    await user.click(screen.getByRole("button", { name: "Save note" }));
    await startedPromise;
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    openPalette();
    await user.click(await screen.findByRole("option", { name: "Resume capture draft" }));
    const pendingSave = await screen.findByRole("button", { name: "Saving…" });
    expect(pendingSave.hasAttribute("disabled")).toBe(true);
    expect(createNote).toHaveBeenCalledTimes(1);
    release();
    await waitFor(async () => expect((await bridge.listNotes()).notes).toHaveLength(1));
    expect(createNote).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("restores an editable retry when a save fails after Escape and reopening", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    let started!: () => void;
    let reject!: (cause: Error) => void;
    const startedPromise = new Promise<void>((resolve) => (started = resolve));
    const failedResponse = new Promise<never>((_, fail) => (reject = fail));
    const createNote = vi.spyOn(bridge, "createNote").mockImplementation(async () => {
      started();
      return failedResponse;
    });
    renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    await user.type(await screen.findByRole("textbox", { name: "Note title" }), "Retry me");
    await user.type(await screen.findByRole("textbox", { name: /body/i }), "Retained text");
    await user.click(screen.getByRole("button", { name: "Save note" }));
    await startedPromise;
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    openPalette();
    await user.click(await screen.findByRole("option", { name: "Resume capture draft" }));
    expect(await screen.findByRole("button", { name: "Saving…" })).toBeTruthy();
    reject(new Error("save response failed"));
    expect(await screen.findByText("save response failed")).toBeTruthy();
    const retry = await screen.findByRole("button", { name: "Save note" });
    expect(retry.hasAttribute("disabled")).toBe(false);
    const body = screen.getByRole("textbox", { name: /body/i });
    expect(body.textContent).toContain("Retained text");
    expect(createNote).toHaveBeenCalledTimes(1);
    expect((await bridge.listNotes()).notes).toHaveLength(0);
  });

  it("retains a capture draft across Site to Home to Site palette remounts", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    render(
      <ThemeProvider store={preferenceStore}>
        <ToastProvider>
          <CommandProvider>
            <CaptureSessionProvider>
              <MemoryRouter initialEntries={["/site"]}>
                <Routes>
                  <Route path="/site" element={<RemountablePaletteRoute bridge={bridge} site />} />
                  <Route
                    path="/home"
                    element={<RemountablePaletteRoute bridge={bridge} site={false} />}
                  />
                </Routes>
              </MemoryRouter>
            </CaptureSessionProvider>
          </CommandProvider>
        </ToastProvider>
      </ThemeProvider>,
    );
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    await user.type(await screen.findByRole("textbox", { name: "Note title" }), "Across routes");
    await user.type(await screen.findByRole("textbox", { name: /body/i }), "Must remain here");
    await user.click(screen.getByRole("button", { name: "Back to results" }));
    await user.click(await screen.findByRole("option", { name: /^Library Scratchpad/ }));
    expect(await screen.findByText("Home route")).toBeTruthy();
    openPalette();
    await user.type(screen.getByRole("combobox", { name: /search or run/i }), "@demo");
    await user.click(await screen.findByRole("option", { name: /Demo/ }));
    expect(await screen.findByText("Site route")).toBeTruthy();
    openPalette();
    await user.click(await screen.findByRole("option", { name: "Resume capture draft" }));
    expect(
      ((await screen.findByRole("textbox", { name: "Note title" })) as HTMLInputElement).value,
    ).toBe("Across routes");
    expect((await screen.findByRole("textbox", { name: /body/i })).textContent).toContain(
      "Must remain here",
    );
  });

  it("keeps rejected in-flight drafts across a route remount and guards palette discard", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    let started!: () => void;
    let reject!: (cause: Error) => void;
    const startedPromise = new Promise<void>((resolve) => (started = resolve));
    const failedResponse = new Promise<never>((_, fail) => (reject = fail));
    const createNote = vi.spyOn(bridge, "createNote");
    let guardedDiscard!: () => boolean;
    render(
      <ThemeProvider store={preferenceStore}>
        <ToastProvider>
          <CommandProvider>
            <CaptureSessionProvider>
              <CaptureDiscardProbe onDiscard={(discard) => (guardedDiscard = discard)} />
              <MemoryRouter initialEntries={["/site"]}>
                <Routes>
                  <Route path="/site" element={<RemountablePaletteRoute bridge={bridge} site />} />
                  <Route
                    path="/home"
                    element={<RemountablePaletteRoute bridge={bridge} site={false} />}
                  />
                </Routes>
              </MemoryRouter>
            </CaptureSessionProvider>
          </CommandProvider>
        </ToastProvider>
      </ThemeProvider>,
    );
    createNote.mockImplementation(async () => {
      started();
      return failedResponse;
    });
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    await user.type(
      await screen.findByRole("textbox", { name: "Note title" }),
      "Retry across routes",
    );
    await user.type(await screen.findByRole("textbox", { name: /body/i }), "Preserve and retry");
    await user.click(screen.getByRole("button", { name: "Save note" }));
    await startedPromise;
    await user.keyboard("{Escape}");
    openPalette();
    expect(screen.queryByRole("option", { name: "Discard capture draft" })).toBeNull();
    expect(guardedDiscard()).toBe(false);
    await user.click(await screen.findByRole("option", { name: /^Library Scratchpad/ }));
    reject(new Error("capture failed; retry is available"));
    expect(await screen.findByText("Home route")).toBeTruthy();
    openPalette();
    await user.click(await screen.findByRole("option", { name: "Resume capture draft" }));
    expect(await screen.findByText("capture failed; retry is available")).toBeTruthy();
    expect(
      ((await screen.findByRole("textbox", { name: "Note title" })) as HTMLInputElement).value,
    ).toBe("Retry across routes");
    expect((await screen.findByRole("textbox", { name: /body/i })).textContent).toContain(
      "Preserve and retry",
    );
    expect(screen.getByRole("button", { name: "Save note" }).hasAttribute("disabled")).toBe(false);
    expect(createNote).toHaveBeenCalledTimes(1);
    await user.click(screen.getByRole("button", { name: "Discard draft" }));
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    expect(screen.queryByText("capture failed; retry is available")).toBeNull();
  });

  it("keeps a dismissed draft visible with Resume and Discard actions", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    await user.type(await screen.findByRole("textbox", { name: /body/i }), "Still here");
    await user.click(screen.getByRole("button", { name: "Back to results" }));
    expect(await screen.findByRole("option", { name: "Resume capture draft" })).toBeTruthy();
    await user.click(screen.getByRole("option", { name: "Resume capture draft" }));
    expect((await screen.findByRole("textbox", { name: /body/i })).textContent).toContain(
      "Still here",
    );
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    openPalette();
    await user.click(await screen.findByRole("option", { name: "Resume capture draft" }));
    expect((await screen.findByRole("textbox", { name: /body/i })).textContent).toContain(
      "Still here",
    );
    await user.click(screen.getByRole("button", { name: "Discard draft" }));
    openPalette();
    expect(await screen.findByRole("option", { name: /^Create note/ })).toBeTruthy();
  });

  it("appends a scratchpad capture through the unmounted revision-checked bridge path", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const go = renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Write to Scratchpad/ }));
    await user.type(await screen.findByRole("textbox", { name: /body/i }), "Quick capture");
    // The capture's own Add, not the editor pill's Add menu.
    const actions = document.querySelector(".pr-capture-actions") as HTMLElement;
    await user.click(within(actions).getByRole("button", { name: "Add" }));
    await waitFor(async () => expect((await bridge.getScratchpad()).body).toBe("Quick capture\n"));
    expect(go).not.toHaveBeenCalled();
    expect(screen.getByText("Current route stays here")).toBeTruthy();
  });

  it("searches note titles and bodies and offers Notes and Scratchpad destinations", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const note = await bridge.createNote({ title: "Research", body: "Unique passage" });
    const go = renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    expect(await screen.findByRole("option", { name: /^Library Notes/ })).toBeTruthy();
    expect(screen.getByRole("option", { name: /^Library Scratchpad/ })).toBeTruthy();
    await user.type(screen.getByRole("combobox", { name: /search or run/i }), "Unique passage");
    const result = await screen.findByRole("option", { name: /Research/ });
    await user.click(result);
    await waitFor(() =>
      expect(go).toHaveBeenCalledWith({ kind: "library-notes", noteId: note.id }),
    );
  });

  it("searches note tags and omits notes that do not match the query", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const note = await bridge.createNote({ title: "Reading", body: "A passage", tags: ["paper"] });
    renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    const query = screen.getByRole("combobox", { name: /search or run/i });
    await user.type(query, "paper");
    expect(await screen.findByRole("option", { name: /Reading/ })).toBeTruthy();
    await user.clear(query);
    await user.type(query, "no-such-note-term");
    await waitFor(() => expect(screen.queryByRole("option", { name: /Reading/ })).toBeNull());
    expect((await bridge.getNote(note.id)).title).toBe("Reading");
  });

  it("runs the Scratchpad navigation result on Enter after the palette closes", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const go = renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    const query = screen.getByRole("combobox", { name: /search or run/i });
    await user.type(query, "Library Scratchpad");
    await screen.findByRole("option", { name: /^Library Scratchpad/ });
    await user.keyboard("{Enter}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await waitFor(() => expect(go).toHaveBeenCalledWith({ kind: "library-scratchpad" }));
  });

  it("navigates from a site route through the real memory-router navigation hook", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const onNavigate = vi.fn();
    render(
      <ThemeProvider store={preferenceStore}>
        <ToastProvider>
          <CommandProvider>
            <MemoryRouter initialEntries={["/sites/demo/overview"]}>
              <Routes>
                <Route
                  path="/sites/demo/overview"
                  element={<SitePaletteRoute bridge={bridge} onNavigate={onNavigate} />}
                />
                <Route
                  path="/library/scratchpad"
                  element={
                    <PaletteProvider>
                      <ScratchpadCaptureProvider bridge={bridge}>
                        <Scratchpad bridge={bridge} onOpen={() => {}} />
                      </ScratchpadCaptureProvider>
                    </PaletteProvider>
                  }
                />
              </Routes>
            </MemoryRouter>
          </CommandProvider>
        </ToastProvider>
      </ThemeProvider>,
    );
    const user = userEvent.setup();
    openPalette();
    await user.type(screen.getByRole("combobox", { name: /search or run/i }), "Library Scratchpad");
    await user.keyboard("{Enter}");
    const body = await screen.findByRole("textbox", { name: /body/i });
    await waitFor(() => expect(document.activeElement).toBe(body));
    expect(screen.getByText(/rough notes and fragments/i)).toBeTruthy();
    expect(onNavigate).toHaveBeenCalledTimes(1);
    expect(onNavigate).toHaveBeenCalledWith({ kind: "library-scratchpad" });
  });

  it("offers device-only setup in the panel before any capture API call", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const create = vi.spyOn(bridge, "createNote");
    const go = renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    await user.click(await screen.findByRole("button", { name: "Start a library on this device" }));
    expect(await screen.findByRole("textbox", { name: "Note title" })).toBeTruthy();
    expect(create).not.toHaveBeenCalled();
    expect(go).not.toHaveBeenCalled();
    expect(screen.getByText("Current route stays here")).toBeTruthy();
  });

  it("does not initialize a Library when the setup check fails transiently", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const getLibrary = bridge.getLibrary.bind(bridge);
    vi.spyOn(bridge, "getLibrary")
      .mockRejectedValueOnce(new Error("temporarily unavailable"))
      .mockImplementation(getLibrary);
    const createLibrary = vi.spyOn(bridge, "createLibrary");
    renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.click(await screen.findByRole("option", { name: /^Create note/ }));
    expect(await screen.findByRole("button", { name: "Retry Library check" })).toBeTruthy();
    expect(createLibrary).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Retry Library check" }));
    expect(
      await screen.findByRole("button", { name: "Start a library on this device" }),
    ).toBeTruthy();
    expect(createLibrary).not.toHaveBeenCalled();
  });

  it("keeps global palette navigation available when note search has no configured Library", async () => {
    const bridge = createFakeBridge(sampleSeed());
    renderCapture(bridge);
    const user = userEvent.setup();
    openPalette();
    await user.type(screen.getByRole("combobox", { name: /search or run/i }), "Reader");
    expect(await screen.findByRole("option", { name: "Reader" })).toBeTruthy();
    expect(await screen.findByText("Search unavailable. Try again.")).toBeTruthy();
  });
});
