import { Button, Dialog, Divider, Notice, Select, Switch } from "@omasiv/components";
import { errorText } from "@omasiv/bridge";
import { useState, type ReactNode } from "react";
import { PageHeader } from "../shell/PageHeader";
import { useShell } from "../shell/ShellContext";
import { useAddSite } from "../onboarding";
import { resetSimulation, simulate, useSimulation, type Simulation } from "../dev/simulate";
import type { NotificationKind, NotificationOutcome } from "@omasiv/bridge";

function Row({ title, note, children }: { title: string; note: string; children: ReactNode }) {
  return (
    <div className="dev-row">
      <div className="dev-what">
        <strong>{title}</strong>
        <span>{note}</span>
      </div>
      {children}
    </div>
  );
}

const NOTIFICATIONS: { kind: NotificationKind; title: string; note: string }[] = [
  {
    kind: "update",
    title: "Update ready",
    note: "The message that an update is ready to restart into.",
  },
  {
    kind: "crosspost",
    title: "Cross-post finished",
    note: "The summary of a cross-post run: 4 posted, 1 failed.",
  },
  {
    kind: "sync",
    title: "Sync failed",
    note: "A site that has started failing to sync.",
  },
];

/** What a test notification's outcome means to the person reading the panel. */
export function outcomeText(kind: NotificationKind, outcome: NotificationOutcome): string {
  switch (outcome) {
    case "sent":
      return `Sent (${kind}). It shows in the notification centre, and a click opens this panel.`;
    case "off":
      return `Not sent: ${kind} is switched off in Settings > Notifications.`;
    case "not-allowed":
      return "Not sent: the system does not allow omasiv to notify. Allow it in Settings > Notifications.";
    case "window-in-front":
      return "Not sent: the window was in front.";
  }
}

/** Debug builds only: open the screens that normally wait for a state (no sites, signed out, loading). */
export function DevRoute() {
  const { dev, go, sites, accounts, devFirstRun, setDevFirstRun, bridge } = useShell();
  const [notice, setNotice] = useState<{ kind: NotificationKind; text: string } | null>(null);
  const sendTest = async (kind: NotificationKind) => {
    if (!bridge.notifications) return;
    try {
      const outcome = await bridge.notifications.test(kind);
      setNotice({ kind, text: outcomeText(kind, outcome) });
    } catch (e) {
      setNotice({ kind, text: e instanceof Error ? e.message : String(e) });
    }
  };
  const adding = useAddSite();
  const [crash, setCrash] = useState(false);
  const [confirmReset, setConfirmReset] = useState(false);
  const [resetting, setResetting] = useState(false);
  const [resetNote, setResetNote] = useState<{ kind: "info" | "error"; text: string } | null>(null);
  const resetLocal = async () => {
    setResetting(true);
    try {
      await bridge.resetLocalData();
      setResetNote({
        kind: "info",
        text: "Deleted. Quit and reopen omasiv to start as a fresh install.",
      });
    } catch (e) {
      setResetNote({ kind: "error", text: errorText(e) });
    } finally {
      setResetting(false);
      setConfirmReset(false);
    }
  };
  const sim = useSimulation();
  const empty = (k: keyof Simulation["empty"], on: boolean) =>
    simulate({ empty: { ...sim.empty, [k]: on } });
  if (crash) throw new Error("Developer tools: a test error");
  if (!dev) return <Notice kind="info">Developer tools are only in debug builds.</Notice>;
  const first = (on: boolean, step: "add-site" | "sign-in") => {
    setDevFirstRun(on);
    go({ kind: "onboarding", step });
  };
  return (
    <div className="dev">
      <PageHeader title="Developer tools" />
      <p className="dev-note">
        Debug build only. {sites.length} {sites.length === 1 ? "site" : "sites"}, {accounts.length}{" "}
        {accounts.length === 1 ? "account" : "accounts"} on this device. Simulation settings are
        temporary. Press ⌘⇧D to come back.
      </p>
      <Divider title="Onboarding" />
      <Row
        title="First run"
        note="Welcome, sign in, repository, set up, adding, found: the full page."
      >
        <Button onPress={() => first(true, "add-site")}>Open</Button>
      </Row>
      <Row title="Add site, in the app" note="The same flow with a way back (as from Home).">
        <Button onPress={() => first(false, "add-site")}>Open page</Button>
        <Button onPress={() => adding?.open()}>Open sheet</Button>
      </Row>
      <Row title="Sign in" note="The device-flow screen on its own.">
        <Button onPress={() => first(false, "sign-in")}>Open</Button>
      </Row>
      <Row
        title="Open a folder offline"
        note="Turns on simulated offline mode and opens the folder picker. Confirming Add site adds the folder to this device."
      >
        <Button
          disabled={!adding}
          onPress={() => {
            simulate({ offline: true });
            adding?.openLocal();
          }}
        >
          Open folder picker
        </Button>
      </Row>
      <Divider title="Pretend" />
      <Row
        title="Offline"
        note="Anything that needs the network is refused, and Sync, Add site and Publish show their offline states."
      >
        <Switch
          label="Offline"
          hideLabel
          checked={sim.offline}
          onChange={(v) => simulate({ offline: v })}
        />
      </Row>
      <Row
        title="Slow responses"
        note="Every call waits before it answers, so screens stay in their loading state. Reload a screen to see it."
      >
        <Select
          bare
          label="Delay"
          value={String(sim.delay)}
          onChange={(v) => simulate({ delay: Number(v) })}
          options={[
            { value: "0", label: "Off" },
            { value: "2000", label: "2 seconds" },
            { value: "8000", label: "8 seconds" },
            { value: "-1", label: "Never answers" },
          ]}
        />
      </Row>
      <Row
        title="Next Add site fails"
        note="Open Add site and finish it to see the failure screen and its fix."
      >
        <Select
          bare
          label="Failure"
          value={sim.failAdd}
          onChange={(v) => simulate({ failAdd: v as Simulation["failAdd"] })}
          options={[
            { value: "", label: "Works" },
            { value: "offline", label: "Offline" },
            { value: "not-installed", label: "App not installed" },
            { value: "auth", label: "No access" },
            { value: "folder", label: "Folder not found" },
            { value: "other", label: "Other error" },
          ]}
        />
      </Row>
      <Row
        title="Empty lists"
        note="Reopen a screen to see its empty state. Deploys shows a linked project with no builds."
      >
        <Switch label="Entries" checked={sim.empty.entries} onChange={(v) => empty("entries", v)} />
        <Switch label="Drafts" checked={sim.empty.drafts} onChange={(v) => empty("drafts", v)} />
        <Switch label="Saved" checked={sim.empty.saved} onChange={(v) => empty("saved", v)} />
        <Switch label="Feeds" checked={sim.empty.feeds} onChange={(v) => empty("feeds", v)} />
        <Switch label="Home" checked={sim.empty.home} onChange={(v) => empty("home", v)} />
        <Switch label="Deploys" checked={sim.empty.deploys} onChange={(v) => empty("deploys", v)} />
      </Row>
      <Row
        title="Reset"
        note="Back to the real app. Screens reload their lists when you open them again."
      >
        <Button onPress={resetSimulation}>Reset all</Button>
      </Row>
      <Row
        title="Local data"
        note="Deletes every site, account and local-only item on this device. Drafts already on the host stay there."
      >
        <Button variant="danger" onPress={() => setConfirmReset(true)}>
          Delete local data…
        </Button>
      </Row>
      {resetNote && <Notice kind={resetNote.kind}>{resetNote.text}</Notice>}
      {confirmReset && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && !resetting && setConfirmReset(false)}
          title="Delete everything on this device?"
          description="Sites, accounts, tokens, the library, the reader and all local-only work are deleted for good. Saves not yet pushed are lost. There is no backup."
          actions={
            <>
              <Button disabled={resetting} onPress={() => setConfirmReset(false)}>
                Cancel
              </Button>
              <Button variant="danger" disabled={resetting} onPress={() => void resetLocal()}>
                {resetting ? "Deleting…" : "Delete everything"}
              </Button>
            </>
          }
        />
      )}
      <Divider title="Notifications" />
      {NOTIFICATIONS.map(({ kind, title, note }) => (
        <Row key={kind} title={title} note={note}>
          <Button disabled={!bridge.notifications} onPress={() => void sendTest(kind)}>
            Send
          </Button>
        </Row>
      ))}
      {notice && <Notice kind="info">{notice.text}</Notice>}
      <Divider title="Other states" />
      <Row title="Loading" note="The screen shown while sites and accounts load.">
        <Button onPress={() => go({ kind: "loading" })}>Open</Button>
      </Row>
      <Row title="Route error" note="Throws while drawing this screen, to see its error page.">
        <Button onPress={() => setCrash(true)}>Throw</Button>
      </Row>
      {devFirstRun && (
        <Notice kind="info">
          First run is forced on: onboarding shows as a fresh install until you reload.
        </Notice>
      )}
    </div>
  );
}
