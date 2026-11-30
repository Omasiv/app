import { useEffect, useState } from "react";
import { errorText, type Bridge } from "@omasiv/bridge";
import { usePlatform } from "@omasiv/commands";
import { Notice, ShortcutField } from "@omasiv/components";

/**
 * The shortcut that opens the capture window (ADR 0076). There is no default key: the person
 * records one, and a key another app already holds is refused with the previous one kept.
 */
export function CaptureShortcut({ bridge }: { bridge: Bridge }) {
  const shell = bridge.capture;
  const mac = usePlatform() === "mac";
  const [shortcut, setShortcut] = useState("");
  const [problem, setProblem] = useState("");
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

  const run = async (action: () => Promise<void>, after: () => void) => {
    setBusy(true);
    setError("");
    try {
      await action();
      after();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <ShortcutField
        label="Capture shortcut"
        help="A key from anywhere that opens a small window for a quick note to the Scratchpad. It needs a modifier, such as Command or Control."
        value={shortcut}
        mac={mac}
        disabled={busy}
        onRecord={(accel) =>
          run(
            () => shell.setShortcut(accel),
            () => {
              setShortcut(accel);
              setProblem("");
            },
          )
        }
        onClear={() =>
          run(
            () => shell.clearShortcut(),
            () => {
              setShortcut("");
              setProblem("");
            },
          )
        }
      />
      {problem && <Notice kind="warn">{problem}</Notice>}
      {error && <Notice kind="error">{error}</Notice>}
    </>
  );
}
