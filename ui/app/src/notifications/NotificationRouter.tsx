import { useEffect, useRef } from "react";
import type { NotificationsBridge } from "@omasiv/bridge";
import { useOpenTarget } from "../shell/useOpenTarget";
import { useShell } from "../shell/ShellContext";

/**
 * Opens the screen a clicked notification named. It takes the target the shell kept when the
 * window was brought up, and listens for the next click while it is mounted. It waits for the
 * site list, so a target can be checked against the sites this device has.
 */
export function NotificationRouter({ bridge }: { bridge: NotificationsBridge | undefined }) {
  const { sitesLoaded } = useShell();
  const open = useOpenTarget();
  // The subscription is made once the sites are loaded; the latest opener is read through a ref.
  const openRef = useRef(open);
  openRef.current = open;
  useEffect(() => {
    if (!bridge || !sitesLoaded) return;
    const take = () => void bridge.takeOpened().then((t) => openRef.current(t));
    take();
    return bridge.onOpened(take);
  }, [bridge, sitesLoaded]);
  return null;
}
