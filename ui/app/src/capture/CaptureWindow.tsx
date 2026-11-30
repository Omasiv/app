import { useCallback, useRef, useState } from "react";
import { errorText, type Bridge } from "@omasiv/bridge";
import { CommandProvider, useCommands } from "@omasiv/commands";
import { Notice, ToastProvider } from "@omasiv/components";
import type { PreferenceStore } from "@omasiv/theme";
import { ThemeProvider } from "@omasiv/theme/web";
import { CapturePanel, LibraryCaptureGate, type CaptureDraft } from "../notes/CapturePanel";
import { ScratchpadCaptureProvider, useScratchpadCapture } from "../notes/scratchpadCapture";

const empty: CaptureDraft = { mode: "scratchpad", title: "", body: "" };

/**
 * The small window the capture hotkey opens (ADR 0076). It shows the capture editor for the
 * Scratchpad on its own, with the theme and command registry it needs and no shell around it.
 */
export function CaptureWindow({
  bridge,
  preferences,
}: {
  bridge: Bridge;
  preferences: PreferenceStore;
}) {
  return (
    <ThemeProvider store={preferences}>
      <ToastProvider>
        <CommandProvider>
          <ScratchpadCaptureProvider bridge={bridge}>
            <div className="pr-capture-window">
              {/* On a Mac the title bar is hidden: this strip keeps the traffic lights clear and
                  drags the window. */}
              <div className="pr-capture-bar" aria-hidden="true" />
              <LibraryCaptureGate bridge={bridge}>
                <CaptureBody bridge={bridge} />
              </LibraryCaptureGate>
            </div>
          </ScratchpadCaptureProvider>
        </CommandProvider>
      </ToastProvider>
    </ThemeProvider>
  );
}

function CaptureBody({ bridge }: { bridge: Bridge }) {
  const { append } = useScratchpadCapture();
  const shell = bridge.capture;
  // The draft is kept here as well as in the editor, so ⌘Return can save what is typed.
  const [draft, setDraft] = useState<CaptureDraft>(empty);
  const latest = useRef<CaptureDraft>(empty);
  const dirty = useRef(false);
  // Changing the key remounts the editor, which is how a discarded or saved draft is cleared.
  const [panelKey, setPanelKey] = useState(0);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const changed = useCallback(
    (next: CaptureDraft) => {
      latest.current = next;
      setDraft(next);
      const now = next.body.trim() !== "";
      if (now !== dirty.current) {
        dirty.current = now;
        void shell?.setDirty(now);
      }
    },
    [shell],
  );

  // Appends the thought, then clears the editor and hides the window. An empty thought throws, so
  // the editor shows why and nothing is written.
  const save = useCallback(
    async (next: CaptureDraft) => {
      setSaving(true);
      setError("");
      try {
        await append(next.body);
      } finally {
        setSaving(false);
      }
      latest.current = empty;
      setDraft(empty);
      setPanelKey((k) => k + 1);
      dirty.current = false;
      await shell?.setDirty(false);
      await shell?.saved();
      await shell?.hide();
    },
    [append, shell],
  );

  const discard = () => {
    latest.current = empty;
    setDraft(empty);
    setPanelKey((k) => k + 1);
    setError("");
    dirty.current = false;
    void shell?.setDirty(false);
  };

  useCommands([
    {
      id: "capture.save",
      title: "Add to Scratchpad",
      keys: "$mod+Enter",
      allowInInputs: true,
      palette: false,
      run: () => save(latest.current).catch((cause) => setError(errorText(cause))),
    },
    {
      id: "capture.hide",
      title: "Hide capture window",
      keys: "Escape",
      allowInInputs: true,
      palette: false,
      run: () => void shell?.hide(),
    },
  ]);

  if (!shell) return <Notice kind="error">Capture is not available in this window.</Notice>;

  return (
    <CapturePanel
      key={panelKey}
      initial={draft}
      onChange={changed}
      onSave={save}
      onDismiss={() => void shell.hide()}
      onDiscard={discard}
      saving={saving}
      errorMessage={error}
      onError={setError}
      saveKeys="$mod+Enter"
    />
  );
}
