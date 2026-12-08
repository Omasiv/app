import {
  Button,
  ChevronRightIcon,
  Checkbox,
  Dialog,
  Notice,
  RowButton,
  toast,
} from "@omasiv/components";
import { useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type LibraryStatus } from "@omasiv/bridge";
import { RepositoryPicker } from "../library/RepositoryPicker";
import { timeAgo } from "../time";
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
  pending(): Promise<number>;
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
    pending: async () => (await b.getLibrarySyncState()).pending,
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
    pending: async () => 0,
  },
});

const WORDS = {
  library: { name: "Library", noun: "Library", lc: "library" },
  reader: { name: "Reader", noun: "Reader", lc: "reader" },
};

/** A modal takes focus when it opens, so Escape reaches it. */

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
  const [pending, setPending] = useState(0);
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
    void api.pending().then(setPending, () => setPending(0));
    if (what === "remove") void api.count().then(setContents, () => setContents(""));
  };
  const chooseRepository = () => {
    setPicking("set");
    void api.pending().then(setPending, () => setPending(0));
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
      <section className="rp-card" aria-label={`${w.noun} repository`}>
        <p className="rp-lede">{lede}</p>
        {error && (
          <Notice
            kind="error"
            title={linked || device ? "That didn't work." : "Download failed."}
            actions={
              <Button size="small" onPress={() => setError("")}>
                Dismiss
              </Button>
            }
          >
            {`${error} Nothing was changed on this device.`}
          </Notice>
        )}
        {!status && !error && <SkelRows n={2} tile label="Loading the repository" />}

        {status && !status.set && !picking && (
          <div className="rp-choices">
            <RowButton disabled={busy} onPress={() => void run(() => api.create())}>
              <span className="rp-choice">
                <span className="rp-choice-text">
                  <b>Start on this device</b>
                  <span>
                    Keep it in a folder on this Mac. You can sync it with a repository later.
                  </span>
                </span>
                <ChevronRightIcon className="rp-choice-go" aria-hidden="true" />
              </span>
            </RowButton>
            <RowButton disabled={busy} onPress={() => setPicking("set")}>
              <span className="rp-choice">
                <span className="rp-choice-text">
                  <b>Use a repository I already have</b>
                  <span>
                    Pick one from a connected account. We download it and keep it in sync.
                  </span>
                </span>
                <ChevronRightIcon className="rp-choice-go" aria-hidden="true" />
              </span>
            </RowButton>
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
              <Button variant="primary" disabled={busy} onPress={() => setPicking("attach")}>
                Sync with a repository…
              </Button>
              <Button variant="dangerQuiet" disabled={busy} onPress={() => ask("remove")}>
                Remove from this device
              </Button>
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
              <Button disabled={busy} onPress={() => void run(() => api.sync())}>
                Sync now
              </Button>
              <Button disabled={busy} onPress={chooseRepository}>
                Use another…
              </Button>
              <span className="sp" />
              <Button disabled={busy} onPress={() => ask("unlink")}>
                Unlink
              </Button>
              <Button variant="dangerQuiet" disabled={busy} onPress={() => ask("remove")}>
                Remove from this device
              </Button>
            </div>
          </div>
        )}
      </section>

      {picking && (
        <Dialog
          open
          width={560}
          onOpenChange={(o) => !o && setPicking(null)}
          title="Pick a repository"
          description={
            <>
              {picking === "attach"
                ? `An empty repository is fine; we add the files. Your ${w.lc} is added to it; nothing else in it changes.`
                : `Pick the repository that already holds your ${w.lc}, with at least one commit. It replaces what is on this device.${pending > 0 ? ` ${pending} pending local ${pending === 1 ? "change" : "changes"} will be removed.` : ""}`}
            </>
          }
        >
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
        </Dialog>
      )}

      {confirm &&
        status &&
        (() => {
          const strong = confirm === "remove" && (!linked || pending > 0);
          return (
            <Dialog
              alert
              open
              onOpenChange={(o) => !o && setConfirm(null)}
              title={
                confirm === "unlink"
                  ? `Unlink ${short(status.repoUrl)}?`
                  : `Remove the ${w.noun} from this device?`
              }
              description={`${
                confirm === "unlink"
                  ? `Your ${w.noun} stays on this device and keeps working. It stops syncing. Nothing on ${hostName(status.repoUrl)} is deleted.`
                  : linked
                    ? `The copy on this Mac is deleted. ${short(status.repoUrl)} on ${hostName(status.repoUrl)} is not touched, so you can download it again later.`
                    : `This ${w.noun} is only on this Mac.`
              }${confirm === "remove" && pending > 0 ? ` ${pending} local ${pending === 1 ? "change" : "changes"} are waiting to sync and will also be removed.` : ""}`}
              actions={
                <>
                  <Button onPress={() => setConfirm(null)}>Cancel</Button>
                  <Button
                    variant={confirm === "unlink" ? "primary" : "danger"}
                    disabled={busy || (strong && !understood)}
                    onPress={() =>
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
                  </Button>
                </>
              }
            >
              {strong && (
                <>
                  <Notice kind="error" title="There is no copy anywhere else.">
                    {contents
                      ? contents.charAt(0).toUpperCase() + contents.slice(1)
                      : `Your ${w.lc}`}{" "}
                    will be gone for good.
                  </Notice>
                  <Checkbox
                    checked={understood}
                    onChange={setUnderstood}
                    label="I understand this can't be undone"
                  />
                </>
              )}
            </Dialog>
          );
        })()}
    </div>
  );
}
