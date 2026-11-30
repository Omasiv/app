import { useEffect, useRef } from "react";
import type { UpdatesBridge } from "@omasiv/bridge";
import { useToast } from "@omasiv/components";
import { useUpdateStatus } from "./useUpdateStatus";

/**
 * Tells the person once per version when an update is ready to install. It stays silent while it
 * checks, when nothing is newer, and while it downloads: the About & updates view shows those.
 */
export function UpdateNotice({ updates }: { updates: UpdatesBridge | undefined }) {
  const { toast } = useToast();
  const status = useUpdateStatus(updates);
  // The version already announced this session, so a repeat check does not announce it again.
  const announced = useRef<string | null>(null);

  useEffect(() => {
    if (!updates || !status) return;
    if (status.phase !== "ready" || !status.availableVersion) return;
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
