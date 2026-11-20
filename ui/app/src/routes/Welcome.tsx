import { APP_NAME } from "../shell/brand";
import { useShell } from "../shell/ShellContext";
import { SignIn, AddSiteFlow } from "../onboarding";

/** Sign-in and add-site: no sidebar or header, just the steps. */
export function Welcome() {
  const { screen: s, bridge, accounts, setAccounts, sites, setSites, siteId, setSiteId, refreshSite, dispatch, error } = useShell();
  if (s.kind !== "onboarding") return null;
  return (
    <div className="pr-onboarding">
      {error && <p role="alert" className="pr-error">{error}</p>}
      {s.step === "sign-in" && (
        <SignIn
          bridge={bridge}
          onSignedIn={(a) => {
            setAccounts([...accounts.filter((x) => x.id !== a.id), a]);
            dispatch({
              type: "replace",
              screen: s.fromSettings ? { kind: "settings", siteId: s.fromSettings, tab: "git" } : { kind: "onboarding", step: "add-site" },
            });
          }}
        />
      )}
      {s.step === "add-site" && (
        <AddSiteFlow
          bridge={bridge}
          accounts={accounts}
          sites={sites}
          entry={sites.length === 0 ? "first-run" : "app"}
          onSignedIn={(a) => setAccounts([...accounts.filter((x) => x.id !== a.id), a])}
          onAdded={(site) => setSites((all) => [...all, site])}
          onRemoved={(id) => setSites((all) => all.filter((x) => x.id !== id))}
          onOpen={(site) => {
            if (site.id === siteId) void refreshSite(site.id, true);
            else setSiteId(site.id);
          }}
          onClose={siteId ? () => void refreshSite(siteId, true) : undefined}
        />
      )}
    </div>
  );
}

export function Loading() {
  const { error } = useShell();
  return (
    <div className="pr-onboarding">
      {error && <p role="alert" className="pr-error">{error}</p>}
      <p>Loading {APP_NAME}…</p>
    </div>
  );
}
