import { Badge, Button, Panel, Dialog, Field, Section, toast } from "@omasiv/components";
import { useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type SiteSummary } from "@omasiv/bridge";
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
          <Panel>
            <Field label="Repository" plain action={<Badge state="neutral">Read only</Badge>}>
              <span className="ss-mono">{site.repoUrl}</span>
            </Field>
            <Field label="Branch" plain>
              <span className="ss-mono">{site.branch}</span>
            </Field>
            <Field label="Folder" plain>
              {site.root ? <code>{site.root}</code> : "Whole repository"}
            </Field>
          </Panel>
        </Section>
      )}
      <Section title="Git identity" description="The account used to sync and publish this site.">
        <Panel>
          {account ? (
            <Field
              plain
              help={`${account.host}${account.username ? ` · ${account.username}` : ""}`}
            >
              <b>{account.label}</b>
            </Field>
          ) : (
            <Field plain>
              <span className="pr-muted">
                {site.kind === "local"
                  ? "No sign-in: commits use your repository's own name and email."
                  : "No sign-in: a public or local repository."}
              </span>
            </Field>
          )}
        </Panel>
      </Section>
      {site.kind !== "local" && <SaveHistory bridge={bridge} site={site} onChanged={onChanged} />}
      <Section title="Remove this site" description="Forget it on this device.">
        <Panel danger>
          <Field
            action={
              <Button variant="danger" onPress={() => setRemoving(true)}>
                Remove this site…
              </Button>
            }
          >
            Removes this site's settings and local copy from this device. The repository, its drafts
            and everything published stay on the host; add the site again to get it back.
          </Field>
        </Panel>
      </Section>
      {removing && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setRemoving(false)}
          title={`Remove ${site.name} from this device?`}
          description={
            <>
              {site.kind === "local" &&
                "Your folder and its branches stay as they are. Drafts you haven't published are deleted. "}
              {unpushed > 0 &&
                `${unpushed} ${unpushed === 1 ? "change hasn't" : "changes haven't"} been pushed to your site and will be lost.`}
            </>
          }
          actions={
            <>
              <Button onPress={() => setRemoving(false)}>Cancel</Button>
              <Button
                variant="danger"
                onPress={() =>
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
              </Button>
            </>
          }
        />
      )}
    </>
  );
}
