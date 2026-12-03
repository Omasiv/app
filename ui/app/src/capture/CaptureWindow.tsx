import { useCallback, useRef, useState } from "react";
import { errorText, type Bridge } from "@omasiv/bridge";
import { CommandProvider, formatKeys, useCommands, usePlatform } from "@omasiv/commands";
import { Button, Dialog, Kbd, Notice, ToastProvider } from "@omasiv/components";
import type { PreferenceStore } from "@omasiv/theme";
import { ThemeProvider } from "@omasiv/theme/web";
import { CapturePanel, type CaptureDraft } from "../notes/CapturePanel";
import { LibraryCaptureGate } from "../notes/LibraryCaptureGate";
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
  const platform = usePlatform();
  // The draft is kept here as well as in the editor, so ⌘Return can save what is typed.
  const [draft, setDraft] = useState<CaptureDraft>(empty);
  const latest = useRef<CaptureDraft>(empty);
  const dirty = useRef(false);
  // Changing the key remounts the editor, which is how a discarded or saved draft is cleared.
  const [panelKey, setPanelKey] = useState(0);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const [confirming, setConfirming] = useState(false);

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

  // Dismiss closes the window and throws away any unsaved text, so it asks first when there is
  // some. Nothing typed means nothing to lose, and the window hides at once.
  const requestDismiss = () => {
    if (dirty.current) setConfirming(true);
    else void shell?.hide();
  };

  const discardAndHide = async () => {
    setConfirming(false);
    latest.current = empty;
    setDraft(empty);
    setPanelKey((k) => k + 1);
    setError("");
    dirty.current = false;
    await shell?.setDirty(false);
    await shell?.hide();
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
    // While the confirm is open, Enter discards (Escape keeps editing, the dialog's own close). The
    // command is off otherwise, so Enter keeps making a new line in the editor.
    {
      id: "capture.confirmDiscard",
      title: "Discard draft",
      keys: "Enter",
      enabled: confirming,
      palette: false,
      run: () => void discardAndHide(),
    },
    {
      id: "capture.dismiss",
      title: "Dismiss capture window",
      keys: "Escape",
      allowInInputs: true,
      palette: false,
      run: () => requestDismiss(),
    },
  ]);

  if (!shell) return <Notice kind="error">Capture is not available in this window.</Notice>;

  return (
    <>
      <CapturePanel
        key={panelKey}
        initial={draft}
        onChange={changed}
        onSave={save}
        onDismiss={requestDismiss}
        saving={saving}
        errorMessage={error}
        onError={setError}
        saveKeys="$mod+Enter"
        formatting="selection"
      />
      <Dialog
        alert
        open={confirming}
        onOpenChange={(open) => {
          if (!open) setConfirming(false);
        }}
        title="Discard this draft?"
        description="The text you have typed here is not saved, and it will be lost."
        focusAction="last"
        actions={
          <>
            <Button onPress={() => setConfirming(false)}>
              Keep editing <Kbd aria-hidden>esc</Kbd>
            </Button>
            <Button variant="danger" onPress={() => void discardAndHide()}>
              Discard <Kbd aria-hidden>{formatKeys("Enter", platform)}</Kbd>
            </Button>
          </>
        }
      />
    </>
  );
}
