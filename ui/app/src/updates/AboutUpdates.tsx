import { useState } from "react";
import type { Bridge, UpdateChannel } from "@omasiv/bridge";
import { Button, Field, Notice, RadioGroup, Switch } from "@omasiv/components";
import { isBusy, lastCheckedText, updateSummary } from "./updateText";
import { useUpdateStatus } from "./useUpdateStatus";

const SOURCE_URL = "https://github.com/omasiv/app";
const RELEASES_URL = "https://github.com/omasiv/app/releases";

function messageOf(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/** Settings > About & updates: what this app is, and where its source and releases are. */
export function AboutApp({ bridge }: { bridge: Bridge }) {
  const status = useUpdateStatus(bridge.updates);
  return (
    <>
      <Field label="Version">{status ? status.currentVersion : "—"}</Field>
      <Field label="Licence">AGPL-3.0-or-later</Field>
      <Field
        label="Source"
        help="The code is public. Bugs and ideas are welcome as issues."
        action={
          <Button variant="link" onPress={() => void bridge.openUrl(SOURCE_URL)}>
            github.com/omasiv/app
          </Button>
        }
      >
        Git-backed Markdown CMS for static sites
      </Field>
      <Field
        label="Release notes"
        help="Every published version, with what changed in it."
        action={
          <Button variant="link" onPress={() => void bridge.openUrl(RELEASES_URL)}>
            All releases
          </Button>
        }
      >
        Changes for each version
      </Field>
    </>
  );
}

/**
 * Settings > About & updates: the update channel, the state of the last check, and the actions.
 * The app checks on start and daily, and installs a new version without asking; it waits for a
 * restart, which the person chooses (ADR 0073).
 */
export function AboutUpdates({ bridge }: { bridge: Bridge }) {
  const updates = bridge.updates;
  const status = useUpdateStatus(updates);
  const [failure, setFailure] = useState<string | null>(null);

  if (!updates) return <p className="pr-muted">Updates are not available in this app.</p>;
  if (!status) return <p className="pr-muted">Reading the update status…</p>;

  const attempt = (action: Promise<void>) => {
    setFailure(null);
    action.catch((e: unknown) => setFailure(messageOf(e)));
  };
  const busy = isBusy(status);

  return (
    <>
      <Field label="Channel" align="start">
        <RadioGroup<UpdateChannel>
          label="Update channel"
          value={status.channel}
          onChange={(c) => attempt(updates.setChannel(c))}
          options={[
            { value: "stable", label: "Stable", description: "Published releases only." },
            { value: "beta", label: "Beta", description: "Prereleases too." },
          ]}
        />
      </Field>
      <Field
        label="Automatic checks"
        help="Check when omasiv starts and every 24 hours. Checking by hand always works."
        action={
          <Switch
            label="Check for updates automatically"
            visible={status.automatic ? "On" : "Off"}
            checked={status.automatic}
            onChange={(on) => attempt(updates.setAutomatic(on))}
          />
        }
      />
      <Field
        label="Updates"
        help={lastCheckedText(status) || undefined}
        action={
          <Button disabled={busy} onPress={() => attempt(updates.checkNow())}>
            {busy ? "Checking…" : "Check for updates"}
          </Button>
        }
      >
        {updateSummary(status)}
      </Field>
      {status.phase === "ready" && (
        <Field
          label="Ready to install"
          help="The new version is already in place. If you have unsaved changes, omasiv asks before it quits."
          action={
            <Button variant="primary" onPress={() => attempt(updates.restart())}>
              Restart to update
            </Button>
          }
        >
          omasiv {status.availableVersion}
        </Field>
      )}
      {status.error && <Notice kind="error">The last check reported: {status.error}</Notice>}
      {failure && <Notice kind="error">{failure}</Notice>}
      <Field
        label="Signature"
        help={
          status.signed
            ? "Each update must carry omasiv's signature, or it is refused."
            : "This build does not check a signature yet. Updates are checked against the release checksums only."
        }
      >
        {status.signed ? "Checked" : "Not checked"}
      </Field>
    </>
  );
}
