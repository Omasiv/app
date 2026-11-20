import { APP_NAME } from "../shell/brand";
import { useShell } from "../shell/ShellContext";
import { SignIn, AddSite } from "../onboarding";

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
        <AddSite
          bridge={bridge}
          accounts={accounts}
          onSignIn={() => dispatch({ type: "replace", screen: { kind: "onboarding", step: "sign-in" } })}
          onAdded={(site) => {
            setSites((all) => [...all, site]);
            if (site.id === siteId) void refreshSite(site.id, true);
            else setSiteId(site.id);
          }}
        />
      )}
      {siteId && (
        <p>
          <button type="button" onClick={() => void refreshSite(siteId, true)}>Back to {sites.find((x) => x.id === siteId)?.name}</button>
        </p>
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
