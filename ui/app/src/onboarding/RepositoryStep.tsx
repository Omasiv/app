import {
  Badge,
  Button,
  IconButton,
  Notice,
  RefreshIcon,
  RowButton,
  TextField,
} from "@omasiv/components";
import { useEffect, useMemo, useState } from "react";
import {
  errorText,
  type Account,
  type Bridge,
  type Repository,
  type RepositoryList,
} from "@omasiv/bridge";
import { OfflineNote, useOnline } from "../sync";
import { CancelAction } from "./CancelAction";
import { Busy } from "../loading";
import { StepActions, StepNote } from "./StepActions";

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
  // The install page was opened: coming back to the window is when the list has gone stale.
  const [installing, setInstalling] = useState(false);

  useEffect(() => {
    if (!installing) return;
    const back = () => {
      setInstalling(false);
      setTries((n) => n + 1);
    };
    window.addEventListener("focus", back);
    return () => window.removeEventListener("focus", back);
  }, [installing]);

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
          <Button variant="link" onPress={onSwitchAccount}>
            Switch account
          </Button>
          {onOpenFolder && (
            <Button variant="link" onPress={onOpenFolder}>
              Open a folder instead
            </Button>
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
          <div className="as-search">
            <TextField
              label="Search repositories"
              hideLabel
              type="search"
              placeholder="Search repositories"
              value={filter}
              onChange={setFilter}
              input={{ autoFocus: true }}
            />
            <IconButton
              label="Reload repositories"
              disabled={!repos && !error}
              onPress={() => setTries((n) => n + 1)}
            >
              <RefreshIcon />
            </IconButton>
          </div>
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
                  <Button variant="primary" onPress={() => void bridge.openUrl(repos.installUrl)}>
                    Install on GitHub ↗
                  </Button>
                )}
                <Button onPress={() => setTries((n) => n + 1)}>Check again</Button>
              </div>
            </div>
          )}
          {repos && repos.repositories.length > 0 && (
            <ul className="as-repos" aria-label="Repositories">
              {shown.map((r) => (
                <li key={r.fullName}>
                  <RowButton
                    columns="minmax(0, 1fr) auto auto"
                    disabled={!!busy || !online}
                    onPress={() => void pick(r)}
                  >
                    <span className="as-repo-name">{r.fullName}</span>
                    <span className="as-badges">
                      {r.private && <Badge state="neutral">Private</Badge>}
                      {r.archived && <Badge state="neutral">Archived</Badge>}
                      {!r.canPush && <Badge state="neutral">Read only</Badge>}
                      {r.added && <Badge state="neutral">Added</Badge>}
                      {busy === r.fullName && <Badge state="neutral">Checking…</Badge>}
                    </span>
                    <span className="as-repo-sub">{r.defaultBranch}</span>
                  </RowButton>
                </li>
              ))}
              {shown.length === 0 && <li className="as-none">No repository matches “{filter}”.</li>}
            </ul>
          )}
          {repos?.truncated && (
            <p className="as-foot">
              Showing the first {repos.repositories.length.toLocaleString("en-US")}. Search by name,
              or{" "}
              <Button variant="link" onPress={() => setOther(true)}>
                add it by its address
              </Button>
              .
            </p>
          )}
          <StepNote className="as-repo-foot">
            {repos?.installUrl && repos.repositories.length > 0 && (
              <p className="as-foot">
                Repository missing?
                <Button
                  variant="link"
                  onPress={() => {
                    setInstalling(true);
                    void bridge.openUrl(repos.installUrl);
                  }}
                >
                  Install the app on it ↗
                </Button>
              </p>
            )}
            <p className="as-foot">
              <Button variant="link" onPress={() => setOther(true)}>
                Another git host, or add by address
              </Button>
            </p>
          </StepNote>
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
          <TextField
            label="Repository address"
            type="url"
            value={url}
            onChange={(v) => {
              setUrl(v);
              setBadUrl(false);
            }}
            placeholder="https://git.example.com/you/site.git"
            error={
              badUrl
                ? "That doesn't look like a repository address. It usually ends in .git."
                : undefined
            }
            input={{ autoFocus: true, spellCheck: false }}
          />
          <TextField
            label="Access token (not needed for a public repository)"
            type="password"
            value={token}
            onChange={setToken}
            help="GitLab: Settings › Access tokens, with write_repository. Kept in your system keychain."
            input={{ autoComplete: "off" }}
          />
          <div className="as-actions">
            {github && <Button onPress={() => setOther(false)}>Choose from {hostName}</Button>}
            <Button type="submit" variant="primary" disabled={!!busy || !url || !online}>
              <Busy busy={!!busy} busyLabel="Checking…" label="Check repository" />
            </Button>
          </div>
        </form>
      )}

      <OfflineNote online={online} needs="Adding a site" />
      <StepActions className="as-back">
        <Button onPress={onBack}>Back</Button>
        <CancelAction />
      </StepActions>
    </section>
  );
}
