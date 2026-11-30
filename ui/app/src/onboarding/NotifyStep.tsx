import { Button, Field, Kbd, Notice, Switch } from "@omasiv/components";
import { useEffect, useRef, useState } from "react";
import type { Bridge, NotificationKind, NotificationStatus } from "@omasiv/bridge";
import { NOTIFICATION_KINDS } from "../notifications/kinds";
import { StepActions } from "./StepActions";

function messageOf(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

export interface NotifyStepProps {
  bridge: Bridge;
  /** Goes on to open the site. */
  onContinue(): void;
}

/** First run only: asks for notification access and shows what may notify. Skippable; Settings keeps it. */
export function NotifyStep({ bridge, onContinue }: NotifyStepProps) {
  const n = bridge.notifications;
  const [status, setStatus] = useState<NotificationStatus | null>(null);
  const [failure, setFailure] = useState<string | null>(null);
  const head = useRef<HTMLHeadingElement>(null);
  useEffect(() => head.current?.focus(), []);

  const read = () => n?.status().then(setStatus, (e: unknown) => setFailure(messageOf(e)));
  useEffect(() => {
    void read();
    // read once per bridge
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [n]);

  const setPref = (kind: NotificationKind, on: boolean) => {
    if (!status) return;
    setFailure(null);
    setStatus({ ...status, [kind]: on });
    n?.setPref(kind, on).catch((e: unknown) => {
      setFailure(messageOf(e));
      void read();
    });
  };

  return (
    <section className="as-step" aria-labelledby="as-notify-title">
      <h1 id="as-notify-title" ref={head} tabIndex={-1} className="as-focus">
        Stay in the loop
      </h1>
      <p>
        omasiv can tell you when a new version is ready to restart into, when a cross-post run
        finishes, and when a site starts failing to sync. These only appear while omasiv is in the
        background.
      </p>
      {status && !status.allowed && (
        <div className="as-actions">
          <Button
            variant="primary"
            onPress={() =>
              n?.allow().then(
                () => read(),
                (e: unknown) => setFailure(messageOf(e)),
              )
            }
          >
            Allow notifications
          </Button>
        </div>
      )}
      {status?.allowed && <p className="as-foot">Notifications are allowed for omasiv.</p>}
      {status &&
        NOTIFICATION_KINDS.map(({ kind, label, help }) => (
          <Field
            key={kind}
            label={label}
            help={help}
            action={
              <Switch
                label={label}
                visible={status[kind] ? "On" : "Off"}
                checked={status[kind]}
                onChange={(on) => setPref(kind, on)}
              />
            }
          />
        ))}
      {failure && <Notice kind="error">{failure}</Notice>}
      <StepActions>
        <Button onPress={onContinue}>
          {status?.allowed || status === null ? "Continue" : "Not now"} <Kbd>↵</Kbd>
        </Button>
      </StepActions>
    </section>
  );
}
