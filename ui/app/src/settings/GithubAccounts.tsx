import { Button, StatusBadge, Notice, toast } from "@omasiv/components";
import { useEffect, useState } from "react";
import type { SignInHost } from "../onboarding/SignIn";
import { DeviceSignInDialog } from "./DeviceSignInDialog";
import { TokenHostDialog } from "./TokenHostDialog";
import { errorText, isOffline, type Account, type Bridge, type SiteSummary } from "@omasiv/bridge";
import { sitesOf } from "./uses";

const initials = (s: string) => s.replace(/@.*/, "").slice(0, 2).toUpperCase();
const EXPIRED = /sign in again|has expired|expired/i;

/** Who the app is signed in as: one row each with what it is used for, sign out or sign in again, and a way to add another. */
export function GithubAccounts({
  bridge,
  accounts,
  sites,
  onChanged,
}: {
  bridge: Bridge;
  accounts: Account[];
  sites: SiteSummary[];
  onChanged(accounts: Account[]): void;
}) {
  const [error, setError] = useState("");
  // The host whose sign-in dialog is open; null when none is.
  const [signIn, setSignIn] = useState<SignInHost | null>(null);
  // The token dialog: { } to add a host, { account } to replace that account's token.
  const [tokenFor, setTokenFor] = useState<{ account?: Account } | null>(null);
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
      <div className="pr-rows">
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
                <span className="pr-name-line">
                  <b>{a.username || a.label}</b>
                  {expired[a.id] ? (
                    <StatusBadge state="warn" detail="Sign in again to push and read deploy status">
                      Sign-in expired
                    </StatusBadge>
                  ) : (
                    <StatusBadge state="published">
                      {a.auth === "token" ? "Token" : "Signed in"}
                    </StatusBadge>
                  )}
                </span>
                <span className="pr-sub-plain">{mine.length ? mine.join(", ") : "No sites"}</span>
              </span>
              {/* Signing in again refreshes the session in place; the sites keep the account. */}
              {a.auth === "token" ? (
                <Button
                  variant="default"
                  aria-label={`Replace token ${a.label}`}
                  onPress={() => setTokenFor({ account: a })}
                >
                  Replace token
                </Button>
              ) : (
                <Button
                  variant="default"
                  aria-label={`Sign in again ${a.label}`}
                  onPress={() => setSignIn(a.auth === "gitlab-oauth" ? "gitlab.com" : "github.com")}
                >
                  Sign in again
                </Button>
              )}
              {(!expired[a.id] || a.auth === "token") && (
                <Button
                  variant="dangerQuiet"
                  aria-label={`${a.auth === "token" ? "Remove" : "Sign out"} ${a.label}`}
                  onPress={() => void signOut(a.id)}
                >
                  {a.auth === "token" ? "Remove" : "Sign out"}
                </Button>
              )}
            </div>
          );
        })}
      </div>
      <DeviceSignInDialog
        bridge={bridge}
        open={signIn !== null}
        host={signIn ?? "github.com"}
        onClose={() => setSignIn(null)}
        onSignedIn={(a) => {
          setSignIn(null);
          onChanged([...accounts.filter((x) => x.id !== a.id), a]);
        }}
      />
      <TokenHostDialog
        bridge={bridge}
        open={tokenFor !== null}
        account={tokenFor?.account}
        onClose={() => setTokenFor(null)}
        onSaved={(a) => {
          setTokenFor(null);
          onChanged([...accounts.filter((x) => x.id !== a.id), a]);
        }}
      />
      <div className="pr-acct-add">
        <Button onPress={() => setSignIn("github.com")}>+ Add GitHub account</Button>
        <Button onPress={() => setSignIn("gitlab.com")}>+ Add GitLab account</Button>
        <Button onPress={() => setTokenFor({})}>+ Add host with a token</Button>
      </div>
    </>
  );
}
