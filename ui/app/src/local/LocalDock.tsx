import type { SiteSummary } from "@pressroom/bridge";
import { FolderIcon, Tooltip } from "@pressroom/components";
import { folderGone, folderName, localStatusLine } from "./words";

/**
 * In place of sync status: a local site has nothing to sync, so say where it is. One line (the
 * folder's name and the branch); the full path on hover.
 */
export function LocalDock({ site }: { site: SiteSummary }) {
  const full = site.unavailable ? folderGone(site) : localStatusLine(site);
  return (
    <span role="status" className="pr-sync-status pr-local-dock">
      <Tooltip content={full}>
        <FolderIcon size={12} strokeWidth={1.6} className="pr-sync-ic" />
        <span className="pr-dock-text">
          {site.unavailable ? "Folder missing" : `${folderName(site)} · ${site.branch}`}
        </span>
      </Tooltip>
    </span>
  );
}
