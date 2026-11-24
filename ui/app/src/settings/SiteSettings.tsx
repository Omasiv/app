import { Badge, Card, Field, Section, toast } from "@pressroom/components";
import { useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type SiteSummary } from "@pressroom/bridge";
import { SaveHistory } from "./SaveHistory";
import { LocalSiteSection } from "../local";
import { SiteIdentity } from "./SiteIdentity";

/** Settings > General: where this site lives, who syncs it, its live address and save history, and removing it. */
export function SiteSettings({
  bridge,
  site,
  accounts,
  onChanged,
  onRemoved,
}: {
  bridge: Bridge;
  site: SiteSummary;
  accounts: Account[];
  onChanged(): void;
  onRemoved?(siteId: string): void;
}) {
  const [removing, setRemoving] = useState(false);
  // Changes held on this device are lost with the site (ADR 0062): say so before removing.
  const [unpushed, setUnpushed] = useState(0);
  useEffect(() => {
    if (!removing) return;
    let live = true;
    bridge.listHeld(site.id).then(
      (h) => live && setUnpushed(h.length),
      () => live && setUnpushed(0),
    );
    return () => {
      live = false;
    };
  }, [bridge, site.id, removing]);
  const account = accounts.find((a) => a.id === site.accountId);
  return (
    <>
      <SiteIdentity bridge={bridge} site={site} onChanged={onChanged} />
      {site.kind === "local" ? (
        <LocalSiteSection bridge={bridge} site={site} onChanged={onChanged} />
      ) : (
        <Section
          title="Repository"
          description="Where this site lives. Set when the site was added."
        >
          <Card>
            <Field label="Repository" action={<Badge state="neutral">Read only</Badge>}>
              <span className="ss-mono">{site.repoUrl}</span>
            </Field>
            <Field label="Branch">
              <span className="ss-mono">{site.branch}</span>
            </Field>
            <Field label="Folder">
              {site.root ? <code>{site.root}</code> : "Whole repository"}
            </Field>
          </Card>
        </Section>
      )}
      <Section title="Git identity" description="The account used to sync and publish this site.">
        <Card>
          {account ? (
            <Field help={`${account.host}${account.username ? ` · ${account.username}` : ""}`}>
              <b>{account.label}</b>
            </Field>
          ) : (
            <Field>
              <span className="pr-muted">
                {site.kind === "local"
                  ? "No sign-in: commits use your repository's own name and email."
                  : "No sign-in: a public or local repository."}
              </span>
            </Field>
          )}
        </Card>
      </Section>
      {site.kind !== "local" && <SaveHistory bridge={bridge} site={site} onChanged={onChanged} />}
      <Section title="Remove this site" description="Forget it on this device.">
        <Card danger>
          <Field
            action={
              <button type="button" className="ss-btn-red" onClick={() => setRemoving(true)}>
                Remove this site…
              </button>
            }
          >
            Removes this site's settings and local copy from this device. The repository, its drafts
            and everything published stay on the host; add the site again to get it back.
          </Field>
        </Card>
      </Section>
      {removing && (
        <div role="alertdialog" aria-labelledby="pr-remove-site-title" className="pr-dialog">
          <p id="pr-remove-site-title">Remove {site.name} from this device?</p>
          {site.kind === "local" && (
            <p>
              Your folder and its branches stay as they are. Drafts you haven't published are
              deleted.
            </p>
          )}
          {unpushed > 0 && (
            <p>
              {`${unpushed} ${unpushed === 1 ? "change hasn't" : "changes haven't"} been pushed to your site and will be lost.`}
            </p>
          )}
          <button type="button" onClick={() => setRemoving(false)}>
            Cancel
          </button>
          <button
            type="button"
            className="pr-danger"
            onClick={() =>
              void bridge.removeSite(site.id).then(
                () => onRemoved?.(site.id),
                (e) => {
                  setRemoving(false);
                  toast({ title: errorText(e), kind: "error" });
                },
              )
            }
          >
            Remove site
          </button>
        </div>
      )}
    </>
  );
}
