import { useEffect, useRef } from "react";
import type { Bridge } from "@omasiv/bridge";

/**
 * Asks the hosting project for the site's deploy status (siteId "" = every linked site) when a screen opens
 * and after each sync. While the window is shown, the core's watcher reads a site again while a build runs;
 * onChanged runs each time it does (for this site, or for every site when siteId is ""), so the screen reads
 * its saved status again. Sites with no hosting project cost nothing.
 */
export function useDeployRefresh(
  bridge: Bridge,
  siteId: string,
  generation: number,
  onChanged: () => void,
) {
  const changed = useRef(onChanged);
  changed.current = onChanged;
  useEffect(() => {
    let live = true;
    bridge.refreshDeployStatus(siteId).then(
      (checked) => {
        if (live && checked) changed.current();
      },
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, generation]);
  useEffect(
    () =>
      bridge.onDeploysChanged(siteId, () => {
        changed.current();
      }),
    [bridge, siteId],
  );
}
