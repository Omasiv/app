import { Button, Notice } from "@omasiv/components";
import { errorText, type Bridge } from "@omasiv/bridge";
import { useCallback, useEffect, useState, type ReactNode } from "react";

/** Starts a device-only Library in this panel when capture is requested before setup. */
export function LibraryCaptureGate({ bridge, children }: { bridge: Bridge; children: ReactNode }) {
  const [state, setState] = useState<"loading" | "ready" | "unconfigured" | "failed">("loading");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const check = useCallback(async () => {
    setState("loading");
    setError("");
    try {
      const status = await bridge.getLibrary();
      setState(status.set ? "ready" : "unconfigured");
    } catch (cause) {
      setError(errorText(cause));
      setState("failed");
    }
  }, [bridge]);
  useEffect(() => void check(), [check]);
  const start = async () => {
    setBusy(true);
    setError("");
    try {
      await bridge.createLibrary();
      setState("ready");
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  };
  if (state === "ready") return children;
  if (state === "loading") return <p className="pr-status">Checking your Library…</p>;
  return (
    <section className="pr-capture-setup">
      <p>
        {state === "failed"
          ? "Could not check the Library setup. Retry the check before capturing."
          : "Your Library needs a local setup before it can save notes."}
      </p>
      {error && <Notice kind="error">{error}</Notice>}
      {state === "failed" ? (
        <Button disabled={busy} onPress={() => void check()}>
          Retry Library check
        </Button>
      ) : (
        <Button variant="primary" disabled={busy} onPress={() => void start()}>
          Start a library on this device
        </Button>
      )}
    </section>
  );
}
