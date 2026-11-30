import { Notice } from "@omasiv/components";
import { APP_NAME } from "../shell/brand";
import { useShell } from "../shell/ShellContext";
import { SignIn, AddSiteFlow, useAddSite } from "../onboarding";

/** Sign-in and add-site: no sidebar or header, just the steps. */
export function Welcome() {
  const {
    screen: s,
    bridge,
    accounts,
    setAccounts,
    sites,
    setSites,
    siteId,
    setSiteId,
    refreshSite,
    dispatch,
    error,
    devFirstRun,
    setDevFirstRun,
    go,
  } = useShell();
  const adding = useAddSite();
  if (s.kind !== "onboarding") return null;
  return (
    <div className="pr-onboarding">
      {error && <Notice kind="error">{error}</Notice>}
      {s.step === "sign-in" && (
        <SignIn
          bridge={bridge}
          onSignedIn={(a) => {
            setAccounts([...accounts.filter((x) => x.id !== a.id), a]);
            dispatch({
              type: "replace",
              screen: s.fromSettings
                ? { kind: "settings", siteId: s.fromSettings, tab: "git" }
                : { kind: "onboarding", step: "add-site" },
            });
          }}
        />
      )}
      {s.step === "add-site" && (
        <AddSiteFlow
          bridge={bridge}
          accounts={devFirstRun ? [] : accounts}
          sites={sites}
          entry={sites.length === 0 || devFirstRun ? "first-run" : "app"}
          onSignedIn={(a) => setAccounts([...accounts.filter((x) => x.id !== a.id), a])}
          onAdded={(site) =>
            setSites((all) => (all.some((x) => x.id === site.id) ? all : [...all, site]))
          }
          onRemoved={(id) => setSites((all) => all.filter((x) => x.id !== id))}
          onOpen={(site) => {
            adding?.reset();
            if (site.id === siteId) void refreshSite(site.id, true);
            else setSiteId(site.id);
          }}
          // Cancel leaves the flow: back to the developer tools when they opened the first run,
          // else back to the site when there is one.
          onClose={
            devFirstRun
              ? () => {
                  setDevFirstRun(false);
                  go({ kind: "dev" });
                }
              : siteId
                ? () => void refreshSite(siteId, true)
                : undefined
          }
        />
      )}
    </div>
  );
}

export function Loading() {
  const { error } = useShell();
  return (
    <div className="pl-splash" role="status" aria-live="polite">
      <div className="pl-splash-mark">
        <span className="pl-splash-name">{APP_NAME}</span>
        <span className="pl-splash-bar" aria-hidden="true" />
        <span className="pl-splash-line">Opening your sites…</span>
      </div>
      {error && (
        <div className="pl-splash-error">
          <Notice kind="error">{error}</Notice>
        </div>
      )}
    </div>
  );
}
