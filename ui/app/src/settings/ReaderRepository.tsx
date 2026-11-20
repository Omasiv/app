import { useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type LibraryStatus } from "@pressroom/bridge";
import { LibrarySetup } from "../library/LibrarySetup";
import { timeAgo } from "../drafts";

/** The repository that holds saved items on every device: where it is, sync it, or point at another. */
export function ReaderRepository({ bridge, accounts }: { bridge: Bridge; accounts: Account[] }) {
  const [status, setStatus] = useState<LibraryStatus | null>(null);
  const [changing, setChanging] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let live = true;
    bridge.getLibrary().then((s) => live && setStatus(s), (e) => live && setError(errorText(e)));
    return () => {
      live = false;
    };
  }, [bridge]);

  const run = async (f: () => Promise<LibraryStatus | void>) => {
    setBusy(true);
    setError("");
    try {
      const s = await f();
      if (s) setStatus(s);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="pr-module pr-rows">
      {error && <p role="alert" className="pr-error pr-row-note">{error}</p>}
      {!status && !error && <p className="pr-row-note pr-muted">Loading…</p>}
      {status?.set && !changing && (
        <div className="pr-row-item">
          <span className="pr-avatar pr-avatar-md pr-avatar-reader" aria-hidden="true">R</span>
          <span className="pr-row-main">
            <b>{status.repoUrl.replace(/^https?:\/\//, "").replace(/\.git$/, "")}</b>
            <span className="pr-sub-plain">Branch {status.branch}{status.lastSync ? ` · synced ${timeAgo(status.lastSync, Date.now())}` : ""}</span>
          </span>
          <button type="button" disabled={busy} onClick={() => void run(() => bridge.syncLibrary())}>Sync</button>
          <button type="button" onClick={() => setChanging(true)}>Change</button>
          <button type="button" className="pr-ghost" disabled={busy} onClick={() => void run(async () => { await bridge.removeLibrary(); return { set: false, repoUrl: "", branch: "", accountId: "", lastSync: "" }; })}>Remove</button>
        </div>
      )}
      {status && (!status.set || changing) && (
        <div className="pr-set-card">
          <LibrarySetup bridge={bridge} accounts={accounts} onSet={(s) => { setStatus(s); setChanging(false); }} />
          {changing && <button type="button" onClick={() => setChanging(false)}>Cancel</button>}
        </div>
      )}
    </div>
  );
}
