import { Button, Divider, Notice, Select, Switch } from "@pressroom/components";
import { useState, type ReactNode } from "react";
import { PageHeader } from "../shell/PageHeader";
import { useShell } from "../shell/ShellContext";
import { useAddSite } from "../onboarding";
import { resetSimulation, simulate, useSimulation, type Simulation } from "../dev/simulate";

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

/** Debug builds only: open the screens that normally wait for a state (no sites, signed out, loading). */
export function DevRoute() {
  const { dev, go, sites, accounts, devFirstRun, setDevFirstRun } = useShell();
  const adding = useAddSite();
  const [crash, setCrash] = useState(false);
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
