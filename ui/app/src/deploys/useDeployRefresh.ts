import { useEffect, useRef } from "react";
import type { Bridge } from "@pressroom/bridge";

/**
 * Asks the hosting project for the site's deploy status (siteId "" = every linked site) when a screen opens
 * and after each sync, and every 20 s while a build is running. onChanged runs when a site was checked, so
 * the screen reads its saved status again. Sites with no hosting project cost nothing.
 */
export function useDeployRefresh(
  bridge: Bridge,
  siteId: string,
  generation: number,
  pending: boolean,
  onChanged: () => void,
) {
  const changed = useRef(onChanged);
  changed.current = onChanged;
  useEffect(() => {
    let live = true;
    const run = () => {
      bridge.refreshDeployStatus(siteId).then(
        (checked) => {
          if (live && checked) changed.current();
        },
        () => undefined,
      );
    };
    run();
    const timer = pending ? setInterval(run, 20_000) : undefined;
    return () => {
      live = false;
      if (timer) clearInterval(timer);
    };
  }, [bridge, siteId, generation, pending]);
}
