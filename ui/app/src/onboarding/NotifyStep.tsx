import { useCommands } from "@omasiv/commands";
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

  // Enter goes on, as the key hint on the button says.
  const goOn = status?.allowed || status === null ? "Continue" : "Not now";
  useCommands([
    {
      id: "onboarding.notify.continue",
      title: goOn,
      keys: "Enter",
      palette: false,
      run: onContinue,
    },
  ]);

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
        omasiv can tell you when an update is ready, a cross-post run finishes, or a site fails to
        sync. Only while omasiv is in the background.
      </p>
      {status?.allowed && <p className="as-foot">Notifications are allowed for omasiv.</p>}
      {status &&
        NOTIFICATION_KINDS.map(({ kind, label, help }) => (
          <Field
            key={kind}
            align="start"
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
      {status && !status.allowed ? (
        <StepActions className="as-footer">
          <Button onPress={onContinue}>
            Not now <Kbd>↵</Kbd>
          </Button>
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
        </StepActions>
      ) : (
        <StepActions>
          <Button variant="primary" onPress={onContinue}>
            Continue <Kbd>↵</Kbd>
          </Button>
        </StepActions>
      )}
    </section>
  );
}
