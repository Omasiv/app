import { useEffect, useState } from "react";
import type { Bridge, NotificationKind, NotificationStatus } from "@omasiv/bridge";
import { NOTIFICATION_KINDS } from "./kinds";
import { Button, Field, Notice, Switch } from "@omasiv/components";

function messageOf(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/** Settings > Notifications: which things may notify, and whether the OS allows it. */
export function NotificationSettings({ bridge }: { bridge: Bridge }) {
  const n = bridge.notifications;
  const [status, setStatus] = useState<NotificationStatus | null>(null);
  const [failure, setFailure] = useState<string | null>(null);

  const read = () => n?.status().then(setStatus, (e: unknown) => setFailure(messageOf(e)));

  useEffect(() => {
    void read();
    // read once per bridge; the rows update the status they show
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [n]);

  if (!n) return <p className="pr-muted">Notifications are not available in this app.</p>;
  if (!status) return <p className="pr-muted">Reading the notification settings…</p>;

  const setPref = (kind: NotificationKind, on: boolean) => {
    setFailure(null);
    setStatus({ ...status, [kind]: on });
    n.setPref(kind, on).catch((e: unknown) => {
      setFailure(messageOf(e));
      void read();
    });
  };

  return (
    <>
      {!status.allowed && (
        <Field
          label="Permission"
          help="omasiv cannot show notifications until you allow them. You can change this later in System Settings."
          action={
            <Button
              onPress={() =>
                n.allow().then(
                  () => read(),
                  (e: unknown) => setFailure(messageOf(e)),
                )
              }
            >
              Allow notifications
            </Button>
          }
        >
          Not allowed yet
        </Field>
      )}
      {NOTIFICATION_KINDS.map(({ kind, label, help }) => (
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
    </>
  );
}
