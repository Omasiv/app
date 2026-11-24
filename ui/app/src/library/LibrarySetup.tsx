import { useState } from "react";
import { errorText, type Account, type Bridge, type LibraryStatus } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { RepositoryPicker } from "./RepositoryPicker";
import { Busy } from "../loading";

export interface LibrarySetupProps {
  bridge: Bridge;
  accounts: Account[];
  onSet(status: LibraryStatus): void;
}

/** First run: start a library on this device, or use a repository that already holds one. */
export function LibrarySetup({ bridge, accounts, onSet }: LibrarySetupProps) {
  const [existing, setExisting] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const start = async () => {
    setError("");
    setBusy(true);
    try {
      onSet(await bridge.createLibrary());
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section aria-labelledby="pr-libsetup-title" className="lib-setup">
      <PageHeader title="Library" />
      <h2 id="pr-libsetup-title">Set up your library</h2>
      <p className="pr-muted">
        Save links now, sync later. The library starts on this device as a git repository of its
        own; connect a GitHub repository whenever you want it on your other devices.
      </p>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      <div className="lib-row-btns">
        <button
          type="button"
          className="lib-btn primary"
          onClick={() => void start()}
          disabled={busy}
        >
          <Busy busy={!!busy} busyLabel="Starting…" label="Start a library on this device" />
        </button>
        {!existing && (
          <button type="button" className="lib-btn" onClick={() => setExisting(true)}>
            Use a repository I already have
          </button>
        )}
      </div>
      {existing && (
        <>
          <h3 className="lib-setup-sub">Use an existing library</h3>
          <p className="pr-muted">
            Pick the repository that already holds your saved items, with at least one commit (a
            README is enough).
          </p>
          <RepositoryPicker
            bridge={bridge}
            accounts={accounts}
            confirmLabel="Use as library"
            busyLabel="Setting up…"
            onConfirm={async (c) => onSet(await bridge.setLibrary(c.url, c.branch, c.accountId))}
            onCancel={() => setExisting(false)}
          />
        </>
      )}
    </section>
  );
}
