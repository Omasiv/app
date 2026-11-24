import { toast } from "@pressroom/components";
import { useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type LibraryStatus } from "@pressroom/bridge";
import { RepositoryPicker } from "../library/RepositoryPicker";
import { timeAgo } from "../drafts";
import { Icon } from "../reader/icons";
import { SkelRows } from "../loading";

/** What one of the account-level repositories can do; the Library's and the Reader's differ only in these calls. */
interface RepoApi {
  get(): Promise<LibraryStatus>;
  create(): Promise<LibraryStatus>;
  set(url: string, branch: string, accountId?: string): Promise<LibraryStatus>;
  attach(url: string, branch: string, accountId?: string): Promise<LibraryStatus>;
  unlink(): Promise<LibraryStatus>;
  remove(): Promise<void>;
  sync(): Promise<LibraryStatus>;
  /** What is in it, for the warning before it is removed for good. */
  count(): Promise<string>;
}

const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

const apis = (b: Bridge): Record<"library" | "reader", RepoApi> => ({
  library: {
    get: () => b.getLibrary(),
    create: () => b.createLibrary(),
    set: (u, br, a) => b.setLibrary(u, br, a),
    attach: (u, br, a) => b.attachLibrary(u, br, a),
    unlink: () => b.unlinkLibrary(),
    remove: () => b.removeLibrary(),
    sync: () => b.syncLibrary(),
    count: async () =>
      `${plural((await b.listSaved()).length, "saved link")}, their notes and highlights`,
  },
  reader: {
    get: () => b.getReaderRepo(),
    create: () => b.createReaderRepo(),
    set: (u, br, a) => b.setReaderRepo(u, br, a),
    attach: (u, br, a) => b.attachReaderRepo(u, br, a),
    unlink: () => b.unlinkReaderRepo(),
    remove: () => b.removeReaderRepo(),
    sync: () => b.syncReaderRepo(),
    count: async () =>
      `${plural((await b.listFeedSources()).length, "feed")}, their folders and your read marks`,
  },
});

const WORDS = {
  library: { name: "Library", noun: "Library", lc: "library", icon: "library" as const },
  reader: { name: "Reader", noun: "Reader", lc: "reader", icon: "rss" as const },
};

/** A modal takes focus when it opens, so Escape reaches it. */
const focusDialog = (el: HTMLElement | null) => el?.focus();

const UNSET: LibraryStatus = { set: false, repoUrl: "", branch: "", accountId: "", lastSync: "" };
const short = (u: string) => u.replace(/^https?:\/\//, "").replace(/\.git$/, "");
const hostName = (u: string) =>
  /github\.com/.test(u) ? "GitHub" : /gitlab/.test(u) ? "GitLab" : (short(u).split("/")[0] ?? "");

/**
 * One account-level repository: where it is, connect or unlink a host, forget it on this device.
 * It starts on this device; a host is optional and can be dropped again without losing anything.
 */
export function RepositorySettings({
  bridge,
  accounts,
  kind,
}: {
  bridge: Bridge;
  accounts: Account[];
  kind: "library" | "reader";
}) {
  const api = apis(bridge)[kind];
  const w = WORDS[kind];
  const [status, setStatus] = useState<LibraryStatus | null>(null);
  const [picking, setPicking] = useState<"attach" | "set" | null>(null);
  const [confirm, setConfirm] = useState<"unlink" | "remove" | null>(null);
  const [contents, setContents] = useState("");
  const [understood, setUnderstood] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let live = true;
    api.get().then(
      (s) => live && setStatus(s),
      (e) => live && setError(errorText(e)),
    );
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
      setConfirm(null);
    } catch (e) {
      toast({ title: errorText(e), kind: "error" });
      setConfirm(null);
    } finally {
      setBusy(false);
    }
  };
  const ask = (what: "unlink" | "remove") => {
    setUnderstood(false);
    setConfirm(what);
    if (what === "remove") void api.count().then(setContents, () => setContents(""));
  };

  const linked = !!status?.set && !!status.repoUrl;
  const device = !!status?.set && !status.repoUrl;
  const lede = !status?.set
    ? `Where your ${w.lc} is kept. Pick once; you can change it later.`
    : linked
      ? "Kept in a git repository and synced to this Mac."
      : "Kept on this Mac. Nothing is backed up yet.";

  return (
    <div className="rp">
      <section className="ctl-panel rp-card" aria-label={`${w.noun} repository`}>
        <div className="rp-head">
          <span className="rp-emark">
            <Icon name={w.icon} />
          </span>
          <div>
            <h2>{w.noun} repository</h2>
            <p>{lede}</p>
          </div>
        </div>
        {error && (
          <div role="alert" className="ctl-notice err">
            <Icon name="warn" />
            <div className="grow">
              <b>{linked || device ? "That didn't work." : "Download failed."}</b> {error} Nothing
              was changed on this device.
            </div>
            <button type="button" className="ctl-btn sm" onClick={() => setError("")}>
              Dismiss
            </button>
          </div>
        )}
        {!status && !error && <SkelRows n={2} tile card label="Loading the repository" />}

        {status && !status.set && !picking && (
          <div className="rp-choices">
            <button
              type="button"
              className="rp-choice"
              disabled={busy}
              onClick={() => void run(() => api.create())}
            >
              <b>Start on this device</b>
              <span>Keep it in a folder on this Mac. You can sync it with a repository later.</span>
            </button>
            <button
              type="button"
              className="rp-choice"
              disabled={busy}
              onClick={() => setPicking("set")}
            >
              <b>Use a repository I already have</b>
              <span>Pick one from a connected account. We download it and keep it in sync.</span>
            </button>
          </div>
        )}

        {device && (
          <div className="rp-state">
            <div className="rp-kv">
              <span className="rp-pin">
                <span className="rp-ok" />
                <b>On this device only</b>
              </span>
              <span className="ctl-muted">
                Your {w.lc} is saved here and keeps working without a host.
              </span>
            </div>
            <div className="rp-acts">
              <button
                type="button"
                className="ctl-cta"
                disabled={busy}
                onClick={() => setPicking("attach")}
              >
                Sync with a repository…
              </button>
              <button
                type="button"
                className="ctl-btn danger"
                disabled={busy}
                onClick={() => ask("remove")}
              >
                Remove from this device
              </button>
            </div>
          </div>
        )}

        {linked && status && (
          <div className="rp-state">
            <div className="rp-kv">
              <span className="rp-pin">
                <span className="rp-ok" />
                <b>{short(status.repoUrl)}</b>
                <span className="ctl-mono">{status.branch}</span>
              </span>
              <span className="ctl-muted">
                {hostName(status.repoUrl)}
                {status.lastSync ? ` · Synced ${timeAgo(status.lastSync, Date.now())}` : ""}
              </span>
            </div>
            <div className="rp-acts">
              <button
                type="button"
                className="ctl-btn"
                disabled={busy}
                onClick={() => void run(() => api.sync())}
              >
                Sync now
              </button>
              <button
                type="button"
                className="ctl-btn"
                disabled={busy}
                onClick={() => setPicking("set")}
              >
                Use another…
              </button>
              <span className="sp" />
              <button
                type="button"
                className="ctl-btn"
                disabled={busy}
                onClick={() => ask("unlink")}
              >
                Unlink
              </button>
              <button
                type="button"
                className="ctl-btn danger"
                disabled={busy}
                onClick={() => ask("remove")}
              >
                Remove from this device
              </button>
            </div>
          </div>
        )}
      </section>

      {picking && (
        <div
          className="rp-scrim"
          onMouseDown={(e) => e.target === e.currentTarget && setPicking(null)}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="rp-pt"
            className="rp-dialog rp-pick"
            tabIndex={-1}
            ref={focusDialog}
            onKeyDown={(e) => e.key === "Escape" && setPicking(null)}
          >
            <div className="rp-ph">
              <h3 id="rp-pt">Pick a repository</h3>
              <button
                type="button"
                className="ctl-btn sm icon"
                aria-label="Close"
                onClick={() => setPicking(null)}
              >
                <Icon name="close" />
              </button>
            </div>
            <p className="ctl-muted" style={{ margin: 0 }}>
              {picking === "attach"
                ? `An empty repository is fine; we add the files. Your ${w.lc} is added to it; nothing else in it changes.`
                : `Pick the repository that already holds your ${w.lc}, with at least one commit. It replaces what is on this device.`}
            </p>
            <RepositoryPicker
              bridge={bridge}
              accounts={accounts}
              confirmLabel={picking === "attach" ? "Sync" : "Use this repository"}
              busyLabel="Working…"
              onConfirm={async (c) => {
                setStatus(
                  picking === "attach"
                    ? await api.attach(c.url, c.branch, c.accountId)
                    : await api.set(c.url, c.branch, c.accountId),
                );
                setPicking(null);
              }}
              onCancel={() => setPicking(null)}
            />
          </div>
        </div>
      )}

      {confirm &&
        status &&
        (() => {
          const strong = confirm === "remove" && !linked;
          return (
            <div className="rp-scrim">
              <div
                role="alertdialog"
                aria-labelledby="rp-dt"
                className="rp-dialog"
                onKeyDown={(e) => e.key === "Escape" && setConfirm(null)}
              >
                <h3 id="rp-dt">
                  {confirm === "unlink"
                    ? `Unlink ${short(status.repoUrl)}?`
                    : `Remove the ${w.noun} from this device?`}
                </h3>
                <p>
                  {confirm === "unlink"
                    ? `Your ${w.noun} stays on this device and keeps working. It stops syncing. Nothing on ${hostName(status.repoUrl)} is deleted.`
                    : linked
                      ? `The copy on this Mac is deleted. ${short(status.repoUrl)} on ${hostName(status.repoUrl)} is not touched, so you can download it again later.`
                      : `This ${w.noun} is only on this Mac.`}
                </p>
                {strong && (
                  <>
                    <div className="ctl-notice err">
                      <Icon name="warn" />
                      <div className="grow">
                        <b>There is no copy anywhere else.</b>{" "}
                        {contents
                          ? contents.charAt(0).toUpperCase() + contents.slice(1)
                          : `Your ${w.lc}`}{" "}
                        will be gone for good.
                      </div>
                    </div>
                    <label className="ck">
                      <input
                        type="checkbox"
                        checked={understood}
                        onChange={(e) => setUnderstood(e.target.checked)}
                      />
                      I understand this can't be undone
                    </label>
                  </>
                )}
                <div className="foot">
                  <button
                    type="button"
                    className="ctl-btn"
                    autoFocus
                    onClick={() => setConfirm(null)}
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    className={`ctl-btn ${confirm === "unlink" ? "" : "dangerf"}`}
                    disabled={busy || (strong && !understood)}
                    style={
                      confirm === "unlink"
                        ? {
                            background: "var(--accent)",
                            borderColor: "var(--accent)",
                            color: "var(--accent-ink)",
                          }
                        : undefined
                    }
                    onClick={() =>
                      void run(
                        confirm === "unlink"
                          ? () => api.unlink()
                          : async () => {
                              await api.remove();
                              return UNSET;
                            },
                      )
                    }
                  >
                    {confirm === "unlink"
                      ? "Unlink"
                      : strong
                        ? "Remove for good"
                        : "Remove from this device"}
                  </button>
                </div>
              </div>
            </div>
          );
        })()}
    </div>
  );
}
