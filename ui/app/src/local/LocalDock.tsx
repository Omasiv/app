import type { SiteSummary } from "@pressroom/bridge";
import { folderGone, localStatusLine } from "./words";

/** In place of sync status: a local site has nothing to sync, so say where it is. */
export function LocalDock({ site }: { site: SiteSummary }) {
  const text = site.unavailable ? folderGone(site) : localStatusLine(site);
  return (
    <span role="status" className="pr-sync-status" title={text}>
      <span className="pr-dock-text">{text}</span>
    </span>
  );
}
