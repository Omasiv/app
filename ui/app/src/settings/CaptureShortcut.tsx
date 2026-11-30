import { useEffect, useState } from "react";
import { errorText, type Bridge } from "@omasiv/bridge";
import { acceleratorFromKeys } from "@omasiv/commands";
import { Button, Field, Notice } from "@omasiv/components";

/**
 * The shortcut that opens the capture window (ADR 0076). There is no default key: the person
 * records one, and a key another app already holds is refused with the previous one kept.
 */
export function CaptureShortcut({ bridge }: { bridge: Bridge }) {
  const shell = bridge.capture;
  const [shortcut, setShortcut] = useState("");
  const [problem, setProblem] = useState("");
  const [recording, setRecording] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!shell) return;
    void Promise.all([shell.shortcut(), shell.problem()]).then(
      ([now, stored]) => {
        setShortcut(now);
        setProblem(stored);
      },
      (cause: unknown) => setError(errorText(cause)),
    );
  }, [shell]);

  if (!shell) return null;

  const record = async (accel: string) => {
    setBusy(true);
    setError("");
    try {
      await shell.setShortcut(accel);
      setShortcut(accel);
      setProblem("");
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
      setRecording(false);
    }
  };

  const clear = async () => {
    setBusy(true);
    setError("");
    try {
      await shell.clearShortcut();
      setShortcut("");
      setProblem("");
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Field
      label="Capture shortcut"
      help="A key from anywhere that opens a small window for a quick note to the Scratchpad. It needs a modifier, such as Command or Control."
      action={
        <Button disabled={busy} onPress={() => setRecording(true)}>
          {recording ? "Press a shortcut… (Esc cancels)" : "Record shortcut"}
        </Button>
      }
    >
      <p>
        <span aria-label="Capture shortcut key">{shortcut || "No shortcut set"}</span>
        {shortcut && (
          <>
            {" "}
            <Button disabled={busy} onPress={() => void clear()}>
              Clear
            </Button>
          </>
        )}
      </p>
      {recording && (
        // The recorder listens on its own button, not the window: keys are read only while
        // recording, so the shortcut never fires its own action.
        <input
          aria-label="Shortcut recorder"
          readOnly
          autoFocus
          value=""
          onKeyDown={(event) => {
            event.preventDefault();
            if (event.key === "Escape") {
              setRecording(false);
              return;
            }
            const accel = acceleratorFromKeys({
              code: event.code,
              key: event.key,
              metaKey: event.metaKey,
              ctrlKey: event.ctrlKey,
              altKey: event.altKey,
              shiftKey: event.shiftKey,
            });
            if (accel) void record(accel);
          }}
          onBlur={() => setRecording(false)}
        />
      )}
      {problem && <Notice kind="warn">{problem}</Notice>}
      {error && <Notice kind="error">{error}</Notice>}
    </Field>
  );
}
