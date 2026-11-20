import { useEffect, useMemo, useRef, useState } from "react";
import { isOffline, type Account, type Bridge, type RepositoryList, type SiteSummary } from "@pressroom/bridge";
import { explain, OfflineNote, useOnline } from "../sync";
import { CloneRing } from "./CloneRing";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

export interface AddSiteProps {
  bridge: Bridge;
  accounts: Account[];
  onAdded(site: SiteSummary): void;
  onSignIn(): void;
}

interface Choice {
  label: string;
  cloneUrl: string;
  accountId?: string;
  branches: string[];
  branch: string;
}

/** Pick a repository (GitHub sign-in) or type one in (other hosts), then a branch. */
export function AddSite({ bridge, accounts, onAdded, onSignIn }: AddSiteProps) {
  const github = accounts.find((a) => a.auth === "github-app");
  const [repos, setRepos] = useState<RepositoryList | null>(null);
  const [root, setRoot] = useState("");
  const online = useOnline();
  const [filter, setFilter] = useState("");
  const [choice, setChoice] = useState<Choice | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [url, setUrl] = useState("");
  const [token, setToken] = useState("");
  const [phase, setPhase] = useState("");
  const cancel = useRef<AbortController | null>(null);

  useEffect(() => {
    if (!github) return;
    let live = true;
    bridge.listRepositories(github.id).then((r) => live && setRepos(r), (e) => live && setError(message(e)));
    return () => {
      live = false;
    };
  }, [bridge, github]);

  const shown = useMemo(() => {
    const q = filter.trim().toLowerCase();
    return (repos?.repositories ?? []).filter((r) => r.fullName.toLowerCase().includes(q));
  }, [repos, filter]);

  const check = async (label: string, cloneUrl: string, accountId?: string) => {
    setError("");
    setBusy(true);
    try {
      const info = await bridge.remoteInfo(cloneUrl, accountId);
      const branch = info.defaultBranch || info.branches[0] || "main";
      setChoice({ label, cloneUrl, accountId, branches: info.branches.length ? info.branches : [branch], branch });
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  };

  const checkOther = async () => {
    setError("");
    let accountId: string | undefined;
    if (token) {
      const secret = token;
      setToken(""); // never kept past the submit
      try {
        accountId = (await bridge.addAccount({ host: url, token: secret })).id;
      } catch (e) {
        setError(message(e));
        return;
      }
    }
    await check(url, url, accountId);
  };

  const add = async () => {
    if (!choice) return;
    setError("");
    setBusy(true);
    const operationId = crypto.randomUUID();
    const abort = new AbortController();
    cancel.current = abort;
    setPhase("validating");
    const stop = bridge.onCloneProgress(operationId, (p) => setPhase(p.phase));
    try {
      onAdded(await bridge.addSiteTracked({ operationId, repoUrl: choice.cloneUrl, branch: choice.branch, accountId: choice.accountId ?? "", root: root.trim() }, abort.signal));
    } catch (e) {
      if (!abort.signal.aborted) setError(isOffline(e) ? explain(e, "Adding a site") : message(e));
    } finally {
      stop();
      cancel.current = null;
      setPhase("");
      setBusy(false);
    }
  };

  return (
    <section aria-labelledby="pr-addsite-title">
      <h1 id="pr-addsite-title">Add a site</h1>
      {error && (
        <p role="alert" className="pr-error">{error}</p>
      )}

      {choice ? (
        <div className="pr-card">
          <p>
            <strong>{choice.label}</strong>
          </p>
          <label className="pr-field">
            <span>Branch</span>
            <select value={choice.branch} onChange={(e) => setChoice({ ...choice, branch: e.target.value })}>
              {choice.branches.map((b) => (
                <option key={b} value={b}>{b}</option>
              ))}
            </select>
          </label>
          <label className="pr-field">
            <span>Folder (optional)</span>
            <input value={root} onChange={(e) => setRoot(e.target.value)} placeholder="apps/blog" spellCheck={false} />
            <small className="pr-muted">For a monorepo: the folder holding the site. Leave empty if the site is the whole repository. It can't be changed later.</small>
          </label>
          {busy && phase && <CloneRing phase={phase} />}
          <div className="pr-row">
            {busy
              ? <button type="button" onClick={() => cancel.current?.abort()}>Cancel</button>
              : <button type="button" onClick={() => { setChoice(null); setRoot(""); }}>Back</button>}
            <button type="button" className="pr-primary" onClick={add} disabled={busy || !online}>{busy ? "Adding…" : "Add site"}</button>
          </div>
          <OfflineNote online={online} needs="Adding a site" />
        </div>
      ) : (
        <>
          {github ? (
            <>
              <label className="pr-field">
                <span>Filter repositories</span>
                <input type="search" value={filter} onChange={(e) => setFilter(e.target.value)} />
              </label>
              {!repos && !error && <p className="pr-status">Loading repositories…</p>}
              <ul className="pr-repos" aria-label="Repositories">
                {shown.map((r) => (
                  <li key={r.fullName}>
                    <button type="button" disabled={busy} onClick={() => check(r.fullName, r.cloneUrl, github.id)}>
                      <span>{r.fullName}</span>
                      {r.private && <span className="pr-badge">Private</span>}
                      {r.archived && <span className="pr-badge">Archived</span>}
                      {!r.canPush && <span className="pr-badge">Read only</span>}
                      {r.added && <span className="pr-badge">Added</span>}
                    </button>
                  </li>
                ))}
              </ul>
              {repos?.truncated && <p className="pr-status">Not all repositories are listed. Use the filter, or add one by URL below.</p>}
              {repos?.installUrl && (
                <p>
                  Repository missing?{" "}
                  <button type="button" className="pr-link" onClick={() => void bridge.openUrl(repos.installUrl)}>Install the app on it</button>
                </p>
              )}
            </>
          ) : (
            <p>
              <button type="button" className="pr-primary" onClick={onSignIn}>Sign in with GitHub</button>
            </p>
          )}

          <details className="pr-other">
            <summary>Other git host</summary>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void checkOther();
              }}
            >
              <label className="pr-field">
                <span>Repository URL</span>
                <input type="url" required value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://git.example.com/you/site.git" />
              </label>
              <label className="pr-field">
                <span>Access token (leave empty for a public repository)</span>
                <input type="password" autoComplete="off" value={token} onChange={(e) => setToken(e.target.value)} />
              </label>
              <button type="submit" disabled={busy || !url}>Check repository</button>
            </form>
          </details>
        </>
      )}
    </section>
  );
}
