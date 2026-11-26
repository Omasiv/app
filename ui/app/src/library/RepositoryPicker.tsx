import { Button, Notice, RowButton, TextField } from "@pressroom/components";
import { useEffect, useMemo, useState } from "react";
import { errorText, type Account, type Bridge, type RepositoryList } from "@pressroom/bridge";
import { SkelRows } from "../loading";

export interface RepoChoice {
  url: string;
  branch: string;
  accountId?: string;
}

export interface RepositoryPickerProps {
  bridge: Bridge;
  accounts: Account[];
  /** The button that uses the chosen repository, e.g. "Use as library". */
  confirmLabel: string;
  busyLabel: string;
  /** Rejects with the reason to show; the picker stays open. */
  onConfirm(choice: RepoChoice): Promise<void>;
  onCancel?(): void;
}

/** GitHub's new-repository page with the name and visibility filled in. */
const NEW_REPO =
  "https://github.com/new?name=library&visibility=private&description=Saved+links+for+pressroom";

/** Picks a git repository: from the signed-in GitHub account's, or by URL. */
export function RepositoryPicker({
  bridge,
  accounts,
  confirmLabel,
  busyLabel,
  onConfirm,
  onCancel,
}: RepositoryPickerProps) {
  const github = accounts.find((a) => a.auth === "github-app");
  const [repos, setRepos] = useState<RepositoryList | null>(null);
  const [filter, setFilter] = useState("");
  const [picked, setPicked] = useState<{
    label: string;
    url: string;
    branch: string;
    accountId?: string;
  } | null>(null);
  const [url, setUrl] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [tick, setTick] = useState(0);
  const refresh = () => {
    setRepos(null);
    setError("");
    setTick((n) => n + 1);
  };

  useEffect(() => {
    if (!github) return;
    let live = true;
    bridge.listRepositories(github.id).then(
      (r) => live && setRepos(r),
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, github, tick]);

  const shown = useMemo(() => {
    const q = filter.trim().toLowerCase();
    return (repos?.repositories ?? []).filter(
      (r) => !r.archived && r.canPush && r.fullName.toLowerCase().includes(q),
    );
  }, [repos, filter]);

  const use = async () => {
    if (!picked) return;
    setError("");
    setBusy(true);
    try {
      await onConfirm({
        url: picked.url,
        branch: picked.branch.trim() || "main",
        accountId: picked.accountId,
      });
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="lib-picker">
      {error && <Notice kind="error">{error}</Notice>}
      {picked ? (
        <>
          <strong className="lib-picked-repo">{picked.label}</strong>
          <TextField
            label="Branch"
            value={picked.branch}
            onChange={(branch) => setPicked({ ...picked, branch })}
            input={{ spellCheck: false }}
          />
          <div className="lib-row-btns">
            <Button disabled={busy} onPress={() => setPicked(null)}>
              Back
            </Button>
            <Button variant="primary" disabled={busy} onPress={use}>
              {busy ? busyLabel : confirmLabel}
            </Button>
          </div>
        </>
      ) : (
        <>
          {github && (
            <>
              <TextField
                label="Filter repositories"
                type="search"
                value={filter}
                onChange={setFilter}
              />
              {!repos && !error && <SkelRows n={4} label="Loading repositories" />}
              {shown.length > 0 && (
                <ul className="lib-repos" aria-label="Repositories">
                  {shown.map((r) => (
                    <li key={r.fullName}>
                      <RowButton
                        onPress={() =>
                          setPicked({
                            label: r.fullName,
                            url: r.cloneUrl,
                            branch: r.defaultBranch || "main",
                            accountId: github.id,
                          })
                        }
                      >
                        <span className="lib-repo-name">{r.fullName}</span>
                        {r.private && <span className="lib-badge lib-b-none">Private</span>}
                      </RowButton>
                    </li>
                  ))}
                </ul>
              )}
              {repos && shown.length === 0 && (
                <p className="pr-muted">
                  No repository you can push to matches. Install the app on one, or create a new
                  one.
                </p>
              )}
              <p className="lib-setup-foot">
                {repos?.installUrl && (
                  <Button
                    variant="link"
                    onPress={() => void bridge.openUrl(repos.installUrl).catch(() => {})}
                  >
                    Install the app on more repositories ↗
                  </Button>
                )}
                <Button
                  variant="link"
                  onPress={() => void bridge.openUrl(NEW_REPO).catch(() => {})}
                >
                  Create a new repository ↗
                </Button>
                <Button variant="link" onPress={refresh}>
                  Refresh the list
                </Button>
              </p>
              <p className="pr-muted lib-hint">
                A new repository needs at least one commit: tick “Add a README file” when you create
                it, then install the app on it and refresh.
              </p>
            </>
          )}
          <TextField
            label={github ? "Or a repository URL" : "Repository URL"}
            value={url}
            onChange={setUrl}
            placeholder="https://github.com/you/library.git"
            input={{ spellCheck: false, inputMode: "url" }}
          />
          <div className="lib-row-btns">
            {onCancel && <Button onPress={onCancel}>Cancel</Button>}
            <Button
              variant="primary"
              disabled={!url.trim()}
              onPress={() => setPicked({ label: url.trim(), url: url.trim(), branch: "main" })}
            >
              Next
            </Button>
          </div>
        </>
      )}
    </div>
  );
}
