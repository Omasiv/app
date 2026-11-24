import { Button, Notice } from "@pressroom/components";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  errorText,
  type Account,
  type Bridge,
  type Repository,
  type RepositoryList,
} from "@pressroom/bridge";
import { OfflineNote, useOnline } from "../sync";
import { Busy } from "../loading";

/** What the next step needs to know about the chosen repository. */
export interface RepoChoice {
  label: string;
  cloneUrl: string;
  accountId?: string;
  branches: string[];
  defaultBranch: string;
  readOnly: boolean;
  /** An access token was typed for this host (so a refusal means the token). */
  usedToken: boolean;
  installUrl?: string;
}

export interface RepositoryStepProps {
  bridge: Bridge;
  github?: Account;
  /** Start on the "other host" form. */
  other: boolean;
  onChosen(choice: RepoChoice): void;
  onBack(): void;
  onSwitchAccount(): void;
  /** Use a folder on this computer instead (local site). */
  onOpenFolder?(): void;
}

const ADDRESS = /^(https?:\/\/|git@|ssh:\/\/)\S+$/i;

/** Pick the repository the site lives in: from GitHub, or by address on any host. */
export function RepositoryStep({
  bridge,
  github,
  other: startOther,
  onChosen,
  onBack,
  onSwitchAccount,
  onOpenFolder,
}: RepositoryStepProps) {
  const hostName = github?.host === "gitlab.com" ? "GitLab" : "GitHub";
  const online = useOnline();
  const [other, setOther] = useState(startOther || !github);
  const [repos, setRepos] = useState<RepositoryList | null>(null);
  const [error, setError] = useState("");
  const [filter, setFilter] = useState("");
  const [busy, setBusy] = useState("");
  const [url, setUrl] = useState("");
  const [token, setToken] = useState("");
  const [badUrl, setBadUrl] = useState(false);
  const [tries, setTries] = useState(0);
  const search = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!github || other) return;
    let live = true;
    setRepos(null);
    setError("");
    bridge.listRepositories(github.id).then(
      (r) => live && setRepos(r),
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, github, other, tries]);
  useEffect(() => {
    if (!other) search.current?.focus();
  }, [other, repos]);

  const shown = useMemo(() => {
    const q = filter.trim().toLowerCase();
    return (repos?.repositories ?? []).filter((r) => r.fullName.toLowerCase().includes(q));
  }, [repos, filter]);

  const check = async (
    label: string,
    cloneUrl: string,
    accountId: string | undefined,
    extra: Partial<RepoChoice>,
  ) => {
    setError("");
    setBusy(label);
    try {
      const info = await bridge.remoteInfo(cloneUrl, accountId);
      const branch = info.defaultBranch || info.branches[0] || "main";
      onChosen({
        label,
        cloneUrl,
        accountId,
        branches: info.branches.length ? info.branches : [branch],
        defaultBranch: branch,
        readOnly: false,
        usedToken: false,
        installUrl: repos?.installUrl,
        ...extra,
      });
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy("");
    }
  };

  const pick = (r: Repository) =>
    check(r.fullName, r.cloneUrl, github?.id, { readOnly: !r.canPush });

  const submitOther = async () => {
    if (!ADDRESS.test(url.trim())) {
      setBadUrl(true);
      return;
    }
    setBadUrl(false);
    let accountId: string | undefined;
    if (token) {
      const secret = token;
      setToken(""); // never kept past the submit
      try {
        accountId = (await bridge.addAccount({ host: url.trim(), token: secret })).id;
      } catch (e) {
        setError(errorText(e));
        return;
      }
    }
    await check(url.trim(), url.trim(), accountId, { usedToken: !!accountId });
  };

  return (
    <section aria-labelledby="as-repo-title" className="as-step">
      <h1 id="as-repo-title" tabIndex={-1} className="as-focus">
        {other ? "Add a repository by address" : "Which repository is your site in?"}
      </h1>
      {github && !other && (
        <p className="as-who">
          <span>
            {github.label || github.username || github.host} on {hostName}
          </span>
          <button type="button" className="pr-link" onClick={onSwitchAccount}>
            Switch account
          </button>
          {onOpenFolder && (
            <button type="button" className="pr-link" onClick={onOpenFolder}>
              Open a folder instead
            </button>
          )}
        </p>
      )}
      {error && (
        <Notice
          kind="error"
          actions={
            github &&
            !other &&
            !repos && (
              <Button size="small" onPress={() => setTries((n) => n + 1)}>
                Try again
              </Button>
            )
          }
        >
          {github && !other && !repos
            ? `Couldn't load your repositories. ${hostName} didn't answer in time. Your search is kept.`
            : error}
        </Notice>
      )}

      {!other && github && (
        <>
          <label className="as-search">
            <span className="as-sr">Search repositories</span>
            <input
              ref={search}
              type="search"
              placeholder="Search repositories"
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
            />
          </label>
          {!repos && !error && (
            <p className="pr-status" role="status">
              <span className="as-bar" aria-hidden="true" />
              Asking {hostName} for your repositories…
            </p>
          )}
          {repos && repos.repositories.length === 0 && (
            <div className="as-empty">
              <h2>No repositories yet</h2>
              <p>
                Install the app on GitHub and choose the repository your site is in. Only the ones
                you choose are shared.
              </p>
              <div className="as-actions">
                {repos.installUrl && (
                  <button
                    type="button"
                    className="pr-primary"
                    onClick={() => void bridge.openUrl(repos.installUrl)}
                  >
                    Install on GitHub ↗
                  </button>
                )}
                <button type="button" onClick={() => setTries((n) => n + 1)}>
                  Check again
                </button>
              </div>
            </div>
          )}
          {repos && repos.repositories.length > 0 && (
            <ul className="as-repos" aria-label="Repositories">
              {shown.map((r) => (
                <li key={r.fullName}>
                  <button type="button" disabled={!!busy || !online} onClick={() => void pick(r)}>
                    <span className="as-repo-name">{r.fullName}</span>
                    <span className="as-repo-sub">{r.defaultBranch}</span>
                    <span className="as-badges">
                      {r.private && <span className="pr-badge">Private</span>}
                      {r.archived && <span className="pr-badge">Archived</span>}
                      {!r.canPush && <span className="pr-badge">Read only</span>}
                      {r.added && <span className="pr-badge">Added</span>}
                      {busy === r.fullName && <span className="pr-badge">Checking…</span>}
                    </span>
                  </button>
                </li>
              ))}
              {shown.length === 0 && <li className="as-none">No repository matches “{filter}”.</li>}
            </ul>
          )}
          {repos?.truncated && (
            <p className="as-foot">
              Showing the first {repos.repositories.length.toLocaleString("en-US")}. Search by name,
              or{" "}
              <button type="button" className="pr-link" onClick={() => setOther(true)}>
                add it by its address
              </button>
              .
            </p>
          )}
          {repos?.installUrl && repos.repositories.length > 0 && (
            <p className="as-foot">
              Repository missing?{" "}
              <button
                type="button"
                className="pr-link"
                onClick={() => void bridge.openUrl(repos.installUrl)}
              >
                Install the app on it ↗
              </button>
            </p>
          )}
          <p className="as-foot">
            <button type="button" className="pr-link" onClick={() => setOther(true)}>
              Another git host, or add by address
            </button>
          </p>
        </>
      )}

      {other && (
        <form
          className="as-form"
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            void submitOther();
          }}
        >
          <label className="pr-field">
            <span>Repository address</span>
            <input
              type="url"
              value={url}
              onChange={(e) => {
                setUrl(e.target.value);
                setBadUrl(false);
              }}
              placeholder="https://git.example.com/you/site.git"
              aria-invalid={badUrl}
              aria-describedby={badUrl ? "as-url-err" : undefined}
              autoFocus
              spellCheck={false}
            />
            {badUrl && (
              <small id="as-url-err" className="as-bad">
                That doesn't look like a repository address. It usually ends in .git.
              </small>
            )}
          </label>
          <label className="pr-field">
            <span>
              Access token <small className="pr-muted">(not needed for a public repository)</small>
            </span>
            <input
              type="password"
              autoComplete="off"
              value={token}
              onChange={(e) => setToken(e.target.value)}
            />
            <small className="pr-muted">
              GitLab: Settings › Access tokens, with write_repository. Kept in your system keychain.
            </small>
          </label>
          <div className="as-actions">
            {github && (
              <button type="button" onClick={() => setOther(false)}>
                Choose from {hostName}
              </button>
            )}
            <button type="submit" className="pr-primary" disabled={!!busy || !url || !online}>
              <Busy busy={!!busy} busyLabel="Checking…" label="Check repository" />
            </button>
          </div>
        </form>
      )}

      <OfflineNote online={online} needs="Adding a site" />
      <div className="as-actions as-back">
        <button type="button" onClick={onBack}>
          Back
        </button>
      </div>
    </section>
  );
}
