import type { Bridge, FediverseIdentity, SiteSummary } from "@omasiv/bridge";
import { AccountSection, type AccountRow } from "./AccountSection";

/** Fediverse accounts on this device (Mastodon and compatible servers). */
export function FediverseIdentities({
  bridge,
  sites = [],
  onOpenSite,
}: {
  bridge: Bridge;
  sites?: SiteSummary[];
  onOpenSite?(siteId: string): void;
}) {
  const row = (x: FediverseIdentity): AccountRow => ({
    id: x.id,
    name: x.acct,
    sub: `${x.displayName ? `${x.displayName} · ` : ""}${x.instance}`,
    sites: sites.filter((s) => s.fediverseAcct === x.acct).map((s) => ({ id: s.id, name: s.name })),
    signInAs: x.instance.replace(/^https?:\/\//, ""),
    // No working session on this device (revoked, or missing from the keychain): sign in again on the same server.
    ...(x.signedOut
      ? {
          reauth: {
            value: x.instance.replace(/^https?:\/\//, ""),
            label: "Signed out",
            note: "Posts and replies wait until you sign in.",
          },
        }
      : {}),
  });
  return (
    <AccountSection
      source={bridge}
      row={row}
      onOpenSite={onOpenSite}
      list={() => bridge.listFediverse()}
      start={(v) => bridge.startFediverseSignIn(v)}
      submitCode={(id, code) => bridge.submitFediverseCode(id, code)}
      wait={(id) => bridge.waitFediverseSignIn(id)}
      cancel={(id) => bridge.cancelFediverseSignIn(id)}
      remove={(id) => bridge.removeFediverse(id)}
      openUrl={(u) => void bridge.openUrl(u).catch(() => {})}
      title="Fediverse"
      pageHelp="Mastodon and compatible servers, for posting entries and reading replies."
      emptyTitle="No Fediverse account yet"
      emptyText="Sign in to a Mastodon or compatible server to post entries to it and read replies, from this device. Sign-in opens your browser."
      description="Mastodon and compatible servers, for posting entries and reading replies."
      addLabel="Add account"
      dialogTitle="Add a Fediverse account"
      stepTitle="Your server"
      signInText="Sign-in opens your server. omasiv never sees your password."
      chips={["mastodon.social", "hachyderm.io", "fosstodon.org"]}
      fieldLabel="Server"
      placeholder="e.g. mastodon.social"
      help="The server your account is on. Some servers show a code to paste here instead of returning to the app."
    />
  );
}
