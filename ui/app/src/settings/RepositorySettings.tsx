import { useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type LibraryStatus } from "@pressroom/bridge";
import { RepositoryPicker } from "../library/RepositoryPicker";
import { timeAgo } from "../drafts";

/** What one of the account-level repositories can do; the Library's and the Reader's differ only in these calls. */
interface RepoApi {
  get(): Promise<LibraryStatus>;
  create(): Promise<LibraryStatus>;
  set(url: string, branch: string, accountId?: string): Promise<LibraryStatus>;
  attach(url: string, branch: string, accountId?: string): Promise<LibraryStatus>;
  unlink(): Promise<LibraryStatus>;
  remove(): Promise<void>;
  sync(): Promise<LibraryStatus>;
}

const apis = (b: Bridge): Record<"library" | "reader", RepoApi> => ({
  library: { get: () => b.getLibrary(), create: () => b.createLibrary(), set: (u, br, a) => b.setLibrary(u, br, a), attach: (u, br, a) => b.attachLibrary(u, br, a), unlink: () => b.unlinkLibrary(), remove: () => b.removeLibrary(), sync: () => b.syncLibrary() },
  reader: { get: () => b.getReaderRepo(), create: () => b.createReaderRepo(), set: (u, br, a) => b.setReaderRepo(u, br, a), attach: (u, br, a) => b.attachReaderRepo(u, br, a), unlink: () => b.unlinkReaderRepo(), remove: () => b.removeReaderRepo(), sync: () => b.syncReaderRepo() },
});

const WORDS = {
  library: { noun: "library", what: "saved links", badge: "L" },
  reader: { noun: "Reader repository", what: "feed subscriptions", badge: "R" },
} as const;

const UNSET: LibraryStatus = { set: false, repoUrl: "", branch: "", accountId: "", lastSync: "" };
const short = (u: string) => u.replace(/^https?:\/\//, "").replace(/\.git$/, "");

/**
 * One account-level repository: where it is, connect or unlink a host, forget it on this device.
 * It starts on this device; a host is optional and can be dropped again without losing anything.
 */
export function RepositorySettings({ bridge, accounts, kind }: { bridge: Bridge; accounts: Account[]; kind: "library" | "reader" }) {
  const api = apis(bridge)[kind];
  const w = WORDS[kind];
  const [status, setStatus] = useState<LibraryStatus | null>(null);
  const [picking, setPicking] = useState<"attach" | "set" | null>(null);
  const [confirm, setConfirm] = useState<"unlink" | "remove" | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let live = true;
    api.get().then((s) => live && setStatus(s), (e) => live && setError(errorText(e)));
    return () => {
      live = false;
    };
  }, [bridge, kind]); // eslint-disable-line react-hooks/exhaustive-deps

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
      setConfirm(null);
    }
  };

  const linked = !!status?.set && !!status.repoUrl;
  return (
    <div className="pr-module pr-rows">
      {error && <p role="alert" className="pr-error pr-row-note">{error}</p>}
      {!status && !error && <p className="pr-row-note pr-muted">Loading…</p>}

      {status && !status.set && !picking && (
        <div className="pr-row-item">
          <span className="pr-row-main">
            <b>Not set up on this device</b>
            <span className="pr-sub-plain">Your {w.what} stay on this device until you connect a repository.</span>
          </span>
          <button type="button" className="pr-primary" disabled={busy} onClick={() => void run(() => api.create())}>Start on this device</button>
          <button type="button" disabled={busy} onClick={() => setPicking("set")}>Use a repository I already have</button>
        </div>
      )}

      {status?.set && !picking && (
        <div className="pr-row-item">
          <span className="pr-avatar pr-avatar-md pr-avatar-reader" aria-hidden="true">{w.badge}</span>
          <span className="pr-row-main">
            <b>{linked ? short(status.repoUrl) : "On this device only"}</b>
            <span className="pr-sub-plain">
              {linked
                ? `Branch ${status.branch}${status.lastSync ? ` · synced ${timeAgo(status.lastSync, Date.now())}` : ""}`
                : `Your ${w.what} are not on any host yet.`}
            </span>
          </span>
          {linked ? (
            <>
              <button type="button" disabled={busy} onClick={() => void run(() => api.sync())}>Sync now</button>
              <button type="button" disabled={busy} onClick={() => setConfirm("unlink")}>Unlink</button>
              <button type="button" disabled={busy} onClick={() => setPicking("set")}>Use another…</button>
            </>
          ) : (
            <button type="button" className="pr-primary" disabled={busy} onClick={() => setPicking("attach")}>Sync with a repository…</button>
          )}
          <button type="button" className="pr-ghost" disabled={busy} onClick={() => setConfirm("remove")}>Remove from this device</button>
        </div>
      )}

      {picking && (
        <div className="pr-set-card">
          <p className="pr-muted">
            {picking === "attach"
              ? `Pick an empty repository, or one that doesn't hold these files yet. Your ${w.what} are added to it; nothing else in it changes.`
              : `Pick the repository that already holds your ${w.what}, with at least one commit. It replaces what is on this device.`}
          </p>
          <RepositoryPicker
            bridge={bridge} accounts={accounts}
            confirmLabel={picking === "attach" ? "Sync" : "Use this repository"} busyLabel="Working…"
            onConfirm={async (c) => {
              setStatus(picking === "attach" ? await api.attach(c.url, c.branch, c.accountId) : await api.set(c.url, c.branch, c.accountId));
              setPicking(null);
            }}
            onCancel={() => setPicking(null)}
          />
        </div>
      )}

      {confirm && status && (
        <div className="lib-scrim">
          <div role="alertdialog" aria-labelledby="pr-repo-confirm" className="lib-dialog" onKeyDown={(e) => e.key === "Escape" && setConfirm(null)}>
            <b id="pr-repo-confirm">{confirm === "unlink" ? `Unlink ${short(status.repoUrl)}?` : `Remove the ${w.noun} from this device?`}</b>
            <span className="pr-muted">
              {confirm === "unlink"
                ? `Your ${w.what} stay on this device and nothing on the host is deleted. They just stop syncing, and you can connect a repository again later.`
                : linked
                  ? `This deletes the copy on this device. Everything on ${short(status.repoUrl)} stays, and you can set it up again from there.`
                  : `This deletes your ${w.what} from this device, and there is no copy anywhere else. This can't be undone.`}
            </span>
            <div className="lib-row-btns end">
              <button type="button" className="lib-btn" autoFocus onClick={() => setConfirm(null)}>Cancel</button>
              <button
                type="button" className={confirm === "remove" && !linked ? "lib-btn danger-fill" : "lib-btn primary"} disabled={busy}
                onClick={() => void run(confirm === "unlink" ? () => api.unlink() : async () => { await api.remove(); return UNSET; })}
              >
                {confirm === "unlink" ? "Unlink" : "Remove"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
