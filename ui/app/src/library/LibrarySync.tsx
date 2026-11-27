import { Button, Dialog, Notice } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type LibraryFileChoice,
  type LibrarySyncState,
} from "@pressroom/bridge";
import { useState } from "react";

function download(path: string, side: string, text: string) {
  const blob = new Blob([text], { type: "text/plain;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `${path.split("/").join("_")}.${side}.txt`;
  link.click();
  URL.revokeObjectURL(url);
}

export function LibrarySync({ bridge }: { bridge: Bridge }) {
  const [open, setOpen] = useState(false);
  const [state, setState] = useState<LibrarySyncState | null>(null);
  const [choices, setChoices] = useState<Record<string, "local" | "remote">>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const refresh = async () => {
    setState(await bridge.getLibrarySyncState());
    setChoices({});
  };
  const show = async () => {
    setOpen(true);
    setError("");
    try {
      await refresh();
    } catch (e) {
      setError(errorText(e));
    }
  };
  const sync = async () => {
    setBusy(true);
    setError("");
    try {
      await bridge.syncLibrary();
      await refresh();
    } catch (e) {
      setError(errorText(e));
      try {
        await refresh();
      } catch {
        /* keep the sync error visible */
      }
    } finally {
      setBusy(false);
    }
  };
  const resolve = async () => {
    if (!state) return;
    const selected: LibraryFileChoice[] = state.conflicts.map(
      (c) => ({ path: c.path, choice: choices[c.path] ?? "" }) as LibraryFileChoice,
    );
    setBusy(true);
    setError("");
    try {
      setState(await bridge.resolveLibraryFiles(state.revision, selected));
      setChoices({});
    } catch (e) {
      setError(errorText(e));
      try {
        await refresh();
      } catch {
        /* keep the original error */
      }
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Button onPress={() => void show()}>Library sync</Button>
      {open && (
        <Dialog
          open
          width={680}
          title="Library sync"
          description="Local Library changes stay on this device until you sync."
          onOpenChange={(next) => !next && setOpen(false)}
          actions={
            <>
              <Button onPress={() => setOpen(false)}>Close</Button>
              {state?.conflicts.length ? (
                <Button
                  variant="primary"
                  disabled={busy || state.conflicts.some((c) => !choices[c.path])}
                  onPress={() => void resolve()}
                >
                  Apply file choices
                </Button>
              ) : (
                <Button
                  variant="primary"
                  disabled={busy || !state?.pending}
                  onPress={() => void sync()}
                >
                  Sync changes
                </Button>
              )}
            </>
          }
        >
          {error && <Notice kind="error">{error}</Notice>}
          {state ? (
            <>
              <p>
                {state.pending} pending local {state.pending === 1 ? "change" : "changes"}
              </p>
              {state.conflicts.length === 0 ? (
                <p>No conflicting files.</p>
              ) : (
                <ul className="lib-sync-conflicts">
                  {state.conflicts.map((c) => (
                    <li key={c.path}>
                      <h3>{c.path}</h3>
                      <div role="group" aria-label={`Choose version for ${c.path}`}>
                        <label>
                          <input
                            type="radio"
                            name={`choice-${c.path}`}
                            checked={choices[c.path] === "local"}
                            onChange={() => setChoices((x) => ({ ...x, [c.path]: "local" }))}
                          />{" "}
                          Keep local {c.localDeleted ? "(deleted)" : ""}
                        </label>
                        <Button
                          size="small"
                          disabled={c.localDeleted}
                          onPress={() => download(c.path, "local", c.local)}
                        >
                          Download local
                        </Button>
                        <label>
                          <input
                            type="radio"
                            name={`choice-${c.path}`}
                            checked={choices[c.path] === "remote"}
                            onChange={() => setChoices((x) => ({ ...x, [c.path]: "remote" }))}
                          />{" "}
                          Use remote {c.remoteDeleted ? "(deleted)" : ""}
                        </label>
                        <Button
                          size="small"
                          disabled={c.remoteDeleted}
                          onPress={() => download(c.path, "remote", c.remote)}
                        >
                          Download remote
                        </Button>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </>
          ) : (
            <p>Loading sync status…</p>
          )}
        </Dialog>
      )}
    </>
  );
}
