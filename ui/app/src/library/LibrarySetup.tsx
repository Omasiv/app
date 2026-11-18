import { useEffect, useMemo, useState } from "react";
import { errorText, type Account, type Bridge, type LibraryStatus, type RepositoryList } from "@pressroom/bridge";

export interface LibrarySetupProps {
  bridge: Bridge;
  accounts: Account[];
  onSet(status: LibraryStatus): void;
}

/** Picks the repository that holds saved items on every device. */
export function LibrarySetup({ bridge, accounts, onSet }: LibrarySetupProps) {
  const github = accounts.find((a) => a.auth === "github-app");
  const [repos, setRepos] = useState<RepositoryList | null>(null);
  const [filter, setFilter] = useState("");
  const [picked, setPicked] = useState<{ label: string; url: string; branch: string; accountId?: string } | null>(null);
  const [url, setUrl] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!github) return;
    let live = true;
    bridge.listRepositories(github.id).then((r) => live && setRepos(r), (e) => live && setError(errorText(e)));
    return () => {
      live = false;
    };
  }, [bridge, github]);

  const shown = useMemo(() => {
    const q = filter.trim().toLowerCase();
    return (repos?.repositories ?? []).filter((r) => !r.archived && r.canPush && r.fullName.toLowerCase().includes(q));
  }, [repos, filter]);

  const use = async () => {
    if (!picked) return;
    setError("");
    setBusy(true);
    try {
      onSet(await bridge.setLibrary(picked.url, picked.branch.trim() || "main", picked.accountId));
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section aria-labelledby="pr-libsetup-title">
      <h1 id="pr-libsetup-title">Set up your library</h1>
      <p className="pr-muted">
        Saved links and their copies live in a repository of their own, so they are on every device. Pick one with at least one commit (a README is enough).
      </p>
      {error && <p role="alert" className="pr-error">{error}</p>}
      {picked ? (
        <div className="pr-card">
          <p><strong>{picked.label}</strong></p>
          <label className="pr-field">
            <span>Branch</span>
            <input value={picked.branch} onChange={(e) => setPicked({ ...picked, branch: e.target.value })} spellCheck={false} />
          </label>
          <div className="pr-row">
            <button type="button" onClick={() => setPicked(null)} disabled={busy}>Back</button>
            <button type="button" className="pr-primary" onClick={use} disabled={busy}>{busy ? "Setting up…" : "Use as library"}</button>
          </div>
        </div>
      ) : (
        <>
          {github && (
            <>
              <label className="pr-field">
                <span>Filter repositories</span>
                <input type="search" value={filter} onChange={(e) => setFilter(e.target.value)} />
              </label>
              {!repos && !error && <p className="pr-status">Loading repositories…</p>}
              <ul className="pr-repos" aria-label="Repositories">
                {shown.map((r) => (
                  <li key={r.fullName}>
                    <button type="button" onClick={() => setPicked({ label: r.fullName, url: r.cloneUrl, branch: r.defaultBranch || "main", accountId: github.id })}>
                      <span>{r.fullName}</span>
                      {r.private && <span className="pr-badge">Private</span>}
                    </button>
                  </li>
                ))}
              </ul>
            </>
          )}
          <label className="pr-field">
            <span>Or a repository URL</span>
            <input value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://github.com/you/library.git" spellCheck={false} />
          </label>
          <button type="button" disabled={!url.trim()} onClick={() => setPicked({ label: url.trim(), url: url.trim(), branch: "main" })}>Next</button>
        </>
      )}
    </section>
  );
}
