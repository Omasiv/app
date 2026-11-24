import { Button, Notice, toast } from "@pressroom/components";
import { useEffect, useState } from "react";
import { SignIn } from "../onboarding/SignIn";
import {
  errorText,
  isOffline,
  type Account,
  type Bridge,
  type SiteSummary,
} from "@pressroom/bridge";
import { sitesOf } from "./uses";

const initials = (s: string) => s.replace(/@.*/, "").slice(0, 2).toUpperCase();
const EXPIRED = /sign in again|has expired|expired/i;

/** Who the app is signed in as: one row each with what it is used for, sign out or sign in again, and a way to add another. */
export function GithubAccounts({
  bridge,
  accounts,
  sites,
  onChanged,
  onAdd,
}: {
  bridge: Bridge;
  accounts: Account[];
  sites: SiteSummary[];
  onChanged(accounts: Account[]): void;
  onAdd(): void;
}) {
  const [error, setError] = useState("");
  const [gitlab, setGitlab] = useState(false);
  // Accounts whose sign-in has run out, found by asking the host once when the section opens.
  const [expired, setExpired] = useState<Record<string, boolean>>({});
  const ids = accounts
    .filter((a) => a.auth === "github-app" || a.auth === "gitlab-oauth")
    .map((a) => a.id)
    .join("|");
  useEffect(() => {
    let live = true;
    for (const id of ids.split("|").filter(Boolean)) {
      bridge.listRepositories(id).then(
        () => live && setExpired((x) => ({ ...x, [id]: false })),
        (e) => {
          // Only a sign-in that is really gone counts; being offline says nothing.
          if (live && !isOffline(e) && EXPIRED.test(errorText(e)))
            setExpired((x) => ({ ...x, [id]: true }));
        },
      );
    }
    return () => {
      live = false;
    };
  }, [bridge, ids]);

  const signOut = async (id: string) => {
    setError("");
    try {
      await bridge.removeAccount(id);
      onChanged(accounts.filter((x) => x.id !== id));
    } catch (e) {
      toast({ title: errorText(e), kind: "error" });
    }
  };
  return (
    <>
      <div className="pr-module pr-rows">
        {error && <Notice kind="error">{error}</Notice>}
        {accounts.length === 0 && <p className="pr-row-note pr-muted">No accounts yet.</p>}
        {accounts.map((a) => {
          const mine = sitesOf(a, sites);
          return (
            <div key={a.id} className="pr-row-item">
              {a.avatarUrl ? (
                <img
                  className="pr-avatar pr-avatar-md"
                  src={a.avatarUrl}
                  alt=""
                  width={32}
                  height={32}
                />
              ) : (
                <span className="pr-avatar pr-avatar-md" aria-hidden="true">
                  {initials(a.username || a.label)}
                </span>
              )}
              <span className="pr-row-main">
                <b>{a.username || a.label}</b>
                <span className="pr-sub-plain">{mine.length ? mine.join(", ") : "No sites"}</span>
              </span>
              {expired[a.id] ? (
                <span className="pr-chip pr-chip-warn">Sign-in expired</span>
              ) : (
                <span className="pr-chip pr-chip-ok">
                  {a.auth === "token" ? "Token" : "Signed in"}
                </span>
              )}
              {/* Signing in again refreshes the session in place; the sites keep the account. */}
              <button
                type="button"
                className={expired[a.id] ? undefined : "pr-ghost"}
                aria-label={`Sign in again ${a.label}`}
                onClick={a.auth === "gitlab-oauth" ? () => setGitlab(true) : onAdd}
              >
                Sign in again
              </button>
              {!expired[a.id] && (
                <button
                  type="button"
                  className="pr-ghost"
                  aria-label={`Sign out ${a.label}`}
                  onClick={() => void signOut(a.id)}
                >
                  Sign out
                </button>
              )}
            </div>
          );
        })}
        {gitlab ? (
          <div className="pr-row-note">
            <SignIn
              bridge={bridge}
              host="gitlab.com"
              autoStart
              onBack={() => setGitlab(false)}
              onSignedIn={(a) => {
                setGitlab(false);
                onChanged([...accounts.filter((x) => x.id !== a.id), a]);
              }}
            />
          </div>
        ) : null}
      </div>
      {!gitlab && (
        <div className="pr-acct-add">
          <Button onPress={onAdd}>+ Add GitHub account</Button>
          <Button onPress={() => setGitlab(true)}>+ Add GitLab account</Button>
        </div>
      )}
    </>
  );
}
