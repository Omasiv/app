import { useCallback, useEffect, useRef } from "react";
import type { UpdatesBridge } from "@omasiv/bridge";
import { useToast } from "@omasiv/components";
import { useCommands } from "@omasiv/commands";
import { useUpdateStatus } from "./useUpdateStatus";

/**
 * Tells the person once per version when an update is ready to install, and says what a check
 * they asked for found: up to date, failed, or ready. Background checks stay silent; the About &
 * updates view shows those. The menu's Check for Updates runs the command registered here.
 */
export function UpdateNotice({ updates }: { updates: UpdatesBridge | undefined }) {
  const { toast } = useToast();
  const status = useUpdateStatus(updates);
  // The version already announced this session, so a repeat check does not announce it again.
  const announced = useRef<string | null>(null);
  // A check the person asked for is waiting for its result.
  const asked = useRef(false);

  const check = useCallback(() => {
    if (!updates) return;
    if (status?.phase === "disabled") {
      toast({ title: "Updates are off in this build" });
      return;
    }
    asked.current = true;
    toast({ title: "Checking for updates…" });
    updates.checkNow().catch((e: unknown) => {
      asked.current = false;
      toast({
        kind: "error",
        title: "Could not check for updates",
        body: e instanceof Error ? e.message : String(e),
      });
    });
  }, [updates, status, toast]);
  useCommands([{ id: "check-updates", title: "Check for Updates", group: "App", run: check }]);

  useEffect(() => {
    if (!updates || !status) return;
    if (asked.current && status.phase === "up-to-date") {
      asked.current = false;
      toast({ kind: "success", title: `omasiv ${status.currentVersion} is up to date` });
    } else if (asked.current && status.phase === "error") {
      asked.current = false;
      toast({ kind: "error", title: "Update check failed", body: status.error });
    }
    if (status.phase !== "ready" || !status.availableVersion) return;
    asked.current = false;
    if (announced.current === status.availableVersion) return;
    announced.current = status.availableVersion;
    toast({
      kind: "success",
      title: `omasiv ${status.availableVersion} is ready`,
      body: "Restart to finish updating.",
      action: {
        label: "Restart",
        onPress: () => {
          updates.restart().catch((e: unknown) =>
            toast({
              kind: "error",
              title: "Could not restart",
              body: e instanceof Error ? e.message : String(e),
            }),
          );
        },
      },
    });
  }, [status, toast, updates]);

  return null;
}
