import { useEffect } from "react";
import type { NotificationsBridge } from "@omasiv/bridge";
import { parseScreen } from "../shell/routes";
import type { Screen } from "../shell/nav";
import { useNav } from "../shell/useNav";

/** The screen a clicked notification's address leads to, or null when it leads nowhere. */
export function screenForTarget(target: string): Screen | null {
  if (!target.startsWith("/")) return null;
  const screen = parseScreen(target);
  return screen.kind === "loading" ? null : screen;
}

/**
 * Opens the screen a clicked notification named. It takes the target the shell kept when the
 * window was brought up, and listens for the next click while it is mounted.
 */
export function NotificationRouter({ bridge }: { bridge: NotificationsBridge | undefined }) {
  const [, dispatch] = useNav();
  useEffect(() => {
    if (!bridge) return;
    const open = (target: string) => {
      const screen = screenForTarget(target);
      if (screen) dispatch({ type: "go", screen });
    };
    const take = () => void bridge.takeOpened().then(open);
    take();
    return bridge.onOpened(take);
  }, [bridge, dispatch]);
  return null;
}
