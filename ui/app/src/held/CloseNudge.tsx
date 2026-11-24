import { Button, Dialog } from "@pressroom/components";
import type { Bridge } from "@pressroom/bridge";

/** Counts the changes waiting on every site, for the nudge before quitting. */
export async function heldEverywhere(bridge: Bridge): Promise<{ siteId: string; n: number }[]> {
  const sites = await bridge.listSites();
  return sites.filter((s) => (s.held ?? 0) > 0).map((s) => ({ siteId: s.id, n: s.held ?? 0 }));
}

export interface CloseNudgeProps {
  count: number;
  busy: boolean;
  onPush(): void;
  onKeep(): void;
}

/** Asked when the window closes with changes not pushed: push them first, or keep them for later. */
export function CloseNudge({ count, busy, onPush, onKeep }: CloseNudgeProps) {
  return (
    <Dialog
      alert
      open
      onOpenChange={(o) => !o && onKeep()}
      title={`${count} ${count === 1 ? "change hasn't" : "changes haven't"} been pushed to your site`}
      actions={
        <>
          <Button disabled={busy} onPress={onKeep}>
            Keep for later
          </Button>
          <Button disabled={busy} onPress={onPush}>
            Push
          </Button>
        </>
      }
    />
  );
}
