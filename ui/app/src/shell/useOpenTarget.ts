import { useCallback } from "react";
import { useToast } from "@omasiv/components";
import { screenForTarget } from "./routes";
import { useShell } from "./ShellContext";
import { useNav } from "./useNav";

/**
 * Opens an address that came from outside the window: a notification now, a menu item or a deep
 * link later. The address is one of the app's own (routes.ts). A site this device doesn't have
 * goes to Home with a notice. Returns false when the address leads nowhere.
 */
export function useOpenTarget(): (target: string) => boolean {
  const { sites } = useShell();
  const { toast } = useToast();
  const [, dispatch] = useNav();
  return useCallback(
    (target: string) => {
      const screen = screenForTarget(target);
      if (!screen) return false;
      if ("siteId" in screen && screen.siteId && !sites.some((s) => s.id === screen.siteId)) {
        toast({ kind: "error", title: "That site isn't on this device" });
        dispatch({ type: "go", screen: { kind: "home" } });
        return true;
      }
      dispatch({ type: "go", screen });
      return true;
    },
    [sites, toast, dispatch],
  );
}
