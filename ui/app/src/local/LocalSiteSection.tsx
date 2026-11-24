import { useEffect, useState } from "react";
import { errorText, type Bridge, type SiteSummary } from "@pressroom/bridge";
import { Card, Note, Row, Sec } from "../settings/ss";
import { toast } from "@pressroom/components";
import { SIGN_HELP, SIGN_LABEL, folderGone } from "./words";

/** Settings > General for a local site: its folder, branch and signing; relocating a moved folder. */
export function LocalSiteSection({
  bridge,
  site,
  onChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
}) {
  const [branches, setBranches] = useState<string[]>([site.branch]);
  useEffect(() => {
    if (site.unavailable || !site.folder) return;
    let live = true;
    bridge.probeLocalFolder(site.folder).then(
      (f) => live && setBranches(f.branches.length ? f.branches : [site.branch]),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, site.folder, site.branch, site.unavailable]);
  const run = (p: Promise<unknown>) =>
    p.then(
      () => {
        toast({ title: "Saved", kind: "success" });
        onChanged();
      },
      (e) => toast({ title: errorText(e), kind: "error" }),
    );
  const relocate = async () => {
    const dir = await bridge.pickFolder();
    if (dir) await run(bridge.relocateLocalSite(site.id, dir));
  };
  return (
    <Sec
      title="Folder"
      desc="A site you already have on this computer. Commit and push it with your own git."
    >
      {site.unavailable && (
        <Note
          tone="a"
          role="alert"
          action={
            <button type="button" onClick={() => void relocate()}>
              Choose the folder
            </button>
          }
        >
          {folderGone(site)}
        </Note>
      )}
      <Card>
        <Row k="Folder">
          <span className="ss-mono">{site.folder}</span>
        </Row>
        <Row k="Branch">
          <select
            aria-label="Branch"
            value={site.branch}
            disabled={!!site.unavailable}
            onChange={(e) => void run(bridge.setLocalSiteBranch(site.id, e.target.value))}
          >
            {(branches.includes(site.branch) ? branches : [site.branch, ...branches]).map((b) => (
              <option key={b} value={b}>
                {b}
              </option>
            ))}
          </select>
        </Row>
        <Row
          k={SIGN_LABEL}
          action={
            <input
              type="checkbox"
              className="ss-cb"
              aria-label={SIGN_LABEL}
              checked={!!site.signCommits}
              onChange={(e) => void run(bridge.setSiteSignCommits(site.id, e.target.checked))}
            />
          }
        >
          <span className="pr-muted">{SIGN_HELP}</span>
        </Row>
      </Card>
    </Sec>
  );
}
