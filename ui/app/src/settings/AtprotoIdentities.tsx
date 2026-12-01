import type { AtprotoIdentity, Bridge, SiteSummary } from "@omasiv/bridge";
import { AccountSection, type AccountRow } from "./AccountSection";

/** Bluesky and Standard.site accounts (atproto) on this device. */
export function AtprotoIdentities({
  bridge,
  sites = [],
  onOpenSite,
}: {
  bridge: Bridge;
  sites?: SiteSummary[];
  onOpenSite?(siteId: string): void;
}) {
  const row = (x: AtprotoIdentity): AccountRow => ({
    id: x.id,
    name: `@${x.handle}`,
    sub: x.did,
    sites: sites.filter((s) => s.atprotoDid === x.did).map((s) => ({ id: s.id, name: s.name })),
    signInAs: x.handle,
    // A session from before likes and replies were allowed: signing in again with the same handle fixes it.
    ...(x.canReact === false
      ? {
          reauth: {
            value: x.handle,
            label: "Needs sign-in",
            note: "Sign in again to allow likes and replies.",
          },
        }
      : {}),
  });
  return (
    <AccountSection
      source={bridge}
      row={row}
      onOpenSite={onOpenSite}
      list={() => bridge.listAtproto()}
      start={(v) => bridge.startAtprotoSignIn(v)}
      wait={(id) => bridge.waitAtprotoSignIn(id)}
      cancel={(id) => bridge.cancelAtprotoSignIn(id)}
      remove={(id) => bridge.removeAtproto(id)}
      openUrl={(u) => void bridge.openUrl(u).catch(() => {})}
      title="Bluesky and Standard.site"
      pageHelp="Accounts that publish Standard.site documents and post to Bluesky."
      emptyTitle="No Bluesky account yet"
      emptyText="Sign in with your Bluesky handle to publish Standard.site documents for your sites and post entries to Bluesky, from this device. Sign-in opens your browser."
      description="Post entries to Bluesky and publish Standard.site documents, from this device."
      addLabel="Add account"
      dialogTitle="Add a Bluesky account"
      stepTitle="Your Bluesky handle"
      signInText="Sign-in opens bsky.social. omasiv never sees your password."
      signInHost="bsky.social"
      fieldLabel="Bluesky handle"
      placeholder="e.g. alice.bsky.social"
      help="Your handle, or the domain you use as one."
    />
  );
}
