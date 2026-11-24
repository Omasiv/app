import type { SiteSummary } from "@pressroom/bridge";
import { Tooltip } from "@pressroom/components";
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
        <svg viewBox="0 0 16 16" width="12" height="12" aria-hidden="true" className="pr-sync-ic">
          <path
            d="M2 4.5A1.5 1.5 0 0 1 3.5 3H6l1.5 1.5h5A1.5 1.5 0 0 1 14 6v5.5a1.5 1.5 0 0 1-1.5 1.5h-9A1.5 1.5 0 0 1 2 11.5z"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.4"
            strokeLinejoin="round"
          />
        </svg>
        <span className="pr-dock-text">
          {site.unavailable ? "Folder missing" : `${folderName(site)} · ${site.branch}`}
        </span>
      </Tooltip>
    </span>
  );
}
