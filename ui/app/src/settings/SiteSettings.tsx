import { useState } from "react";
import { errorText, type Account, type Bridge, type SiteSummary } from "@pressroom/bridge";
import { LiveAddress } from "./DeployCheck";
import { SaveHistory } from "./SaveHistory";
import { Card, Chip, Note, Row, Sec } from "./ss";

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
  const [removeError, setRemoveError] = useState("");
  const account = accounts.find((a) => a.id === site.accountId);
  return (
    <>
      <Sec title="Repository" desc="Where this site lives. Set when the site was added.">
        <Card>
          <Row k="Repository" action={<Chip>Read only</Chip>}>
            <span className="ss-mono">{site.repoUrl}</span>
          </Row>
          <Row k="Branch">
            <span className="ss-mono">{site.branch}</span>
          </Row>
          <Row k="Folder">{site.root ? <code>{site.root}</code> : "Whole repository"}</Row>
        </Card>
      </Sec>
      <Sec title="Git identity" desc="The account used to sync and publish this site.">
        <Card>
          {account ? (
            <Row sub={`${account.host}${account.username ? ` · ${account.username}` : ""}`}>
              <b>{account.label}</b>
            </Row>
          ) : (
            <Row>
              <span className="pr-muted">No sign-in: a public or local repository.</span>
            </Row>
          )}
        </Card>
      </Sec>
      <LiveAddress bridge={bridge} site={site} onChanged={onChanged} />
      <SaveHistory bridge={bridge} site={site} onChanged={onChanged} />
      <Sec title="Remove this site" desc="Forget it on this device.">
        <Card danger>
          <Row
            action={
              <button type="button" className="ss-btn-red" onClick={() => setRemoving(true)}>
                Remove this site…
              </button>
            }
          >
            Removes this site's settings and local copy from this device. The repository, its drafts
            and everything published stay on the host; add the site again to get it back.
          </Row>
        </Card>
        {removeError && (
          <Note tone="r" role="alert">
            {removeError}
          </Note>
        )}
      </Sec>
      {removing && (
        <div role="alertdialog" aria-labelledby="pr-remove-site-title" className="pr-dialog">
          <p id="pr-remove-site-title">Remove {site.name} from this device?</p>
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
                  setRemoveError(errorText(e));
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
