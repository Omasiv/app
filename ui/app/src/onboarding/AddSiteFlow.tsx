import { Badge } from "@pressroom/components";
import { useEffect, useRef, useState } from "react";
import type { Account, Bridge, SiteSummary } from "@pressroom/bridge";
import { SignIn, type SignInHost } from "./SignIn";
import { RepositoryStep, type RepoChoice } from "./RepositoryStep";
import { SetupStep, type SetupValues } from "./SetupStep";
import { AddingStep } from "./AddingStep";
import { FoundStep } from "./FoundStep";
import { StepDots, StepList } from "./StepDots";
import { useAddJob } from "./addJob";
import { useAddSite } from "./AddSiteProvider";
import { LocalFolderStep, OPEN_FOLDER, OPEN_FOLDER_SUB } from "../local";

type Step = "welcome" | "signin" | "repository" | "setup" | "adding" | "found" | "local";
const DOT: Record<Step, number> = {
  welcome: -1,
  signin: 0,
  repository: 1,
  setup: 2,
  adding: 3,
  found: 3,
  local: -1,
};
const GENERATORS = ["Hugo", "Zola", "Jekyll", "Astro", "Eleventy"];

export interface AddSiteFlowProps {
  bridge: Bridge;
  accounts: Account[];
  sites: SiteSummary[];
  /** "first-run": nothing is set up yet. "app": launched from a site's sidebar or Home; there is a way back. */
  entry: "first-run" | "app";
  onSignedIn(account: Account): void;
  /** The copy is made and the site is registered; the flow goes on to show what was found. */
  onAdded(site: SiteSummary): void;
  /** The site just added is taken off again (wrong folder). */
  onRemoved(siteId: string): void;
  onOpen(site: SiteSummary): void;
  /** Leave without adding; only when there is somewhere to go back to. */
  onClose?(): void;
  /** Where Close leads back to, as the person sees it: "Home", or the site on screen. */
  backTo?: string;
}

/** Add a site: sign in, pick the repository, set it up, wait for the copy, confirm what was found. */
export function AddSiteFlow({
  bridge,
  accounts,
  sites,
  entry: entryNow,
  onSignedIn,
  onAdded,
  onRemoved,
  onOpen,
  onClose,
  backTo,
}: AddSiteFlowProps) {
  // Adding the first site must not turn "first run" into "from the app" halfway through.
  const [entry] = useState(entryNow);
  const [signed, setSigned] = useState<Account | null>(null);
  // The host the person is signing in to or choosing repositories from; the first signed-in account decides when they have one.
  const [host, setHost] = useState<SignInHost>(() =>
    accounts.find((a) => a.auth === "github-app")
      ? "github.com"
      : accounts.find((a) => a.auth === "gitlab-oauth")
        ? "gitlab.com"
        : "github.com",
  );
  const wanted = host === "gitlab.com" ? "gitlab-oauth" : "github-app";
  const github =
    accounts.find((a) => a.auth === wanted) ?? (signed?.auth === wanted ? signed : undefined);
  const shared = useAddSite();
  const local = useAddJob(bridge);
  const { job, start, cancel, reset, retry } = shared ?? local;
  // Reopened while a copy is running, failed or ready: pick up where it is.
  const [step, setStep] = useState<Step>(
    job.status === "done" && job.site
      ? "found"
      : job.status !== "idle"
        ? "adding"
        : github
          ? "repository"
          : "welcome",
  );
  const [otherHost, setOtherHost] = useState(false);
  const [choice, setChoice] = useState<RepoChoice | null>(null);
  const [values, setValues] = useState<SetupValues | undefined>();
  const [added, setAdded] = useState<SiteSummary | null>(job.site ?? null);
  const root = useRef<HTMLDivElement>(null);

  // Focus moves to each step's heading on arrival.
  useEffect(() => {
    root.current?.querySelector<HTMLElement>(".as-focus")?.focus({ preventScroll: true });
  }, [step]);

  const go = (s: Step) => setStep(s);
  // A copy that finishes while this is open on another screen of the flow (reopened from the capsule).
  useEffect(() => {
    if (step === "adding" && job.status === "done" && job.site) {
      setAdded(job.site);
      setStep("found");
    }
  }, [step, job.status, job.site]);
  // What the add-site form asked for beyond the copy: the name (local sites) and the live
  // address, then its icon. Best effort: the site is added either way.
  const finish = async (site: SiteSummary, extra: { name?: string; liveUrl?: string }) => {
    let out = site;
    try {
      if (extra.name && extra.name !== site.name) {
        await bridge.setSiteName(site.id, extra.name);
        out = { ...out, name: extra.name };
      }
      if (extra.liveUrl) {
        await bridge.setLiveUrl(site.id, extra.liveUrl);
        out = { ...out, liveUrl: extra.liveUrl };
        out = await bridge.refreshSiteIcon(site.id).catch(() => out);
      }
    } catch {
      // Settings > General can set these again.
    }
    return out;
  };
  const add = async (v: SetupValues) => {
    if (!choice) return;
    setValues(v);
    go("adding");
    const site = await start(
      {
        operationId: crypto.randomUUID(),
        repoUrl: choice.cloneUrl,
        branch: v.branch,
        accountId: choice.accountId ?? "",
        root: v.root,
        name: v.name,
      },
      v.name,
      choice.usedToken,
    );
    if (site) {
      const done = await finish(site, { liveUrl: v.liveUrl });
      setAdded(done);
      onAdded(done);
      go("found");
    }
  };
  const back = () => {
    if (step === "repository") return github ? onClose?.() : go("welcome");
    if (step === "setup") return go("repository");
    if (step === "adding") {
      if (job.status === "running") cancel();
      else {
        reset();
        go(choice ? "setup" : "repository");
      }
    } else if (step === "signin") go("welcome");
    else if (step === "welcome") onClose?.();
  };

  return (
    <div
      ref={root}
      className={`as-flow${entry === "first-run" ? " as-page" : ""}`}
      data-entry={entry}
      onKeyDown={(e) => {
        if (e.key === "Escape" && !e.defaultPrevented && step !== "found") back();
      }}
    >
      {entry === "first-run" && <StepList at={step === "found" ? 4 : Math.max(DOT[step], 0)} />}
      <main className="as-stage">
        <div className="as-card" key={step} data-step={step}>
          {entry === "app" && DOT[step] >= 0 && step !== "found" && (
            <div className="as-shtop">
              <StepDots at={DOT[step]} />
              {onClose && (
                <button type="button" className="as-ghost" onClick={onClose}>
                  Back to {backTo ?? "the app"}
                </button>
              )}
            </div>
          )}
          {step === "welcome" && (
            <section className="as-step as-welcome" aria-labelledby="as-welcome-title">
              <h1 id="as-welcome-title" tabIndex={-1} className="as-focus">
                Write for your site, straight into its repository
              </h1>
              <p>
                Connect your git host, pick the repository your site lives in, and start writing.
                Publishing pushes to it, and your host builds the site as it always has. There's no
                server in between.
              </p>
              <ul className="as-points">
                <li>
                  <strong>Your files stay yours.</strong> Edits keep your formatting. Nothing is
                  copied to a service.
                </li>
                <li>
                  <strong>Drafts sync privately.</strong> Unfinished posts move between your devices
                  without going live.
                </li>
                <li>
                  <strong>Works offline.</strong> Write anywhere. Changes go out when you're back.
                </li>
              </ul>
              <p className="as-works">
                Works with{" "}
                {GENERATORS.map((g) => (
                  <Badge key={g} state="neutral">
                    {g}
                  </Badge>
                ))}
              </p>
              <div className="as-actions">
                <button
                  type="button"
                  className="pr-primary"
                  onClick={() => {
                    setHost("github.com");
                    go("signin");
                  }}
                >
                  Continue with GitHub <kbd>↵</kbd>
                </button>
                <button
                  type="button"
                  onClick={() => {
                    setHost("gitlab.com");
                    go("signin");
                  }}
                >
                  Continue with GitLab
                </button>
                <button
                  type="button"
                  className="pr-link"
                  onClick={() => {
                    setOtherHost(true);
                    go("repository");
                  }}
                >
                  Bitbucket or another host
                </button>
              </div>
              <button type="button" className="as-local" onClick={() => go("local")}>
                <strong>{OPEN_FOLDER}</strong>
                <small>{OPEN_FOLDER_SUB}</small>
              </button>
              <p className="as-foot">
                No server in between. The app talks to your git host directly, and your sign-in
                stays in the system keychain.
              </p>
            </section>
          )}
          {step === "signin" && (
            <SignIn
              bridge={bridge}
              host={host}
              autoStart
              onBack={() => go("welcome")}
              onSignedIn={(a) => {
                setSigned(a);
                onSignedIn(a);
                setOtherHost(false);
                go("repository");
              }}
            />
          )}
          {step === "repository" && (
            <RepositoryStep
              bridge={bridge}
              github={github}
              other={otherHost}
              onBack={back}
              onSwitchAccount={() => go("signin")}
              onOpenFolder={() => go("local")}
              onChosen={(c) => {
                setChoice(c);
                setValues(undefined);
                go("setup");
              }}
            />
          )}
          {step === "local" && (
            <LocalFolderStep
              bridge={bridge}
              onBack={() => go(github ? "repository" : "welcome")}
              onAdded={(site, extra) =>
                void finish(site, extra).then((done) => {
                  setAdded(done);
                  onAdded(done);
                  go("found");
                })
              }
            />
          )}
          {step === "setup" && choice && (
            <SetupStep
              choice={choice}
              sites={sites}
              initial={values}
              onBack={() => go("repository")}
              onAdd={(v) => void add(v)}
            />
          )}
          {step === "adding" && (
            <AddingStep
              bridge={bridge}
              job={job}
              onCancel={cancel}
              onBack={() => {
                reset();
                go(choice ? "setup" : "repository");
              }}
              onRetry={() =>
                void retry().then((site) => {
                  if (site) {
                    setAdded(site);
                    onAdded(site);
                    go("found");
                  }
                })
              }
              onBackground={entry === "app" ? onClose : undefined}
            />
          )}
          {step === "found" && added && (
            <FoundStep
              bridge={bridge}
              site={added}
              onOpen={() => onOpen(added)}
              onChooseFolder={async () => {
                await bridge.removeSite(added.id).catch(() => {});
                onRemoved(added.id);
                setAdded(null);
                reset();
                go(added.kind === "local" ? "local" : "setup");
              }}
            />
          )}
        </div>
      </main>
    </div>
  );
}
