import { useCommands } from "@omasiv/commands";
import {
  AstroIcon,
  Badge,
  EleventyIcon,
  FolderIcon,
  GitHubIcon,
  GitIcon,
  GitLabIcon,
  HugoIcon,
  JekyllIcon,
  Kbd,
  NavigationList,
  RowButton,
  StepFlow,
  ZolaIcon,
} from "@omasiv/components";
import { useEffect, useRef, useState } from "react";
import type { Account, Bridge, SiteSummary } from "@omasiv/bridge";
import { SignIn, type SignInHost } from "./SignIn";
import { RepositoryStep, type RepoChoice } from "./RepositoryStep";
import { SetupStep, type SetupValues } from "./SetupStep";
import { AddingStep } from "./AddingStep";
import { FoundStep } from "./FoundStep";
import { StepDots } from "./StepDots";
import { CancelAction, CancelContext } from "./CancelAction";
import { useAddJob } from "./addJob";
import { useAddSite } from "./AddSiteProvider";
import { LocalFolderStep, OPEN_FOLDER, OPEN_FOLDER_SUB } from "../local";
import { StepMap, WelcomeScene } from "./scenes";
import { NotifyStep } from "./NotifyStep";
import { IntroStep } from "./IntroStep";
import { FooterHostContext, StepActions } from "./StepActions";

type Step =
  "intro" | "welcome" | "signin" | "repository" | "setup" | "adding" | "found" | "notify" | "local";
const DOT: Record<Step, number> = {
  welcome: -1,
  signin: 0,
  repository: 1,
  setup: 2,
  adding: 3,
  found: 3,
  notify: -1,
  intro: -1,
  local: -1,
};
// The static-site generators the app works with, each with its mark.
const GENERATORS = [
  { name: "Hugo", Mark: HugoIcon },
  { name: "Zola", Mark: ZolaIcon },
  { name: "Jekyll", Mark: JekyllIcon },
  { name: "Astro", Mark: AstroIcon },
  { name: "Eleventy", Mark: EleventyIcon },
];

export interface AddSiteFlowProps {
  bridge: Bridge;
  accounts: Account[];
  sites: SiteSummary[];
  /** "first-run": nothing is set up yet. "app": launched from a site's sidebar or Home; there is a way back. */
  entry: "first-run" | "app";
  /** Open the folder picker directly. */
  startLocal?: boolean;
  onSignedIn(account: Account): void;
  /** The copy is made and the site is registered; the flow goes on to show what was found. */
  onAdded(site: SiteSummary): void;
  /** The site just added is taken off again (wrong folder). */
  onRemoved(siteId: string): void;
  onOpen(site: SiteSummary): void;
  /** Leave without adding; only when there is somewhere to go back to. */
  onClose?(): void;
}

/** Add a site: sign in, pick the repository, set it up, wait for the copy, confirm what was found. */
export function AddSiteFlow({
  bridge,
  accounts,
  sites,
  entry: entryNow,
  startLocal,
  onSignedIn,
  onAdded,
  onRemoved,
  onOpen,
  onClose,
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
    startLocal
      ? "local"
      : job.status === "done" && job.site
        ? "found"
        : job.status !== "idle"
          ? "adding"
          : github
            ? "repository"
            : entry === "first-run"
              ? "intro"
              : "welcome",
  );
  const [otherHost, setOtherHost] = useState(false);
  const [choice, setChoice] = useState<RepoChoice | null>(null);
  const [values, setValues] = useState<SetupValues | undefined>();
  const [added, setAdded] = useState<SiteSummary | null>(job.site ?? null);

  const go = (s: Step) => setStep(s);
  // The full page keeps the stepper above and the actions below a content area that scrolls.
  const page = entry === "first-run";
  const [footer, setFooter] = useState<HTMLElement | null>(null);
  // The first site asks for notification access once, on the way out of the flow.
  const askNotify = entry === "first-run" && !!bridge.notifications;
  // Each step starts at the top of its scroll box (the full page or the sheet's flow).
  const stageRef = useRef<HTMLElement>(null);
  // The welcome starts on its first choice, so the arrow keys have a place to begin.
  const firstChoice = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (step === "welcome") firstChoice.current?.focus();
  }, [step]);
  // The four ways in, in grid order. Each has a number key (1 to 4) that shows on its card; none is
  // the default, so Enter only chooses the card that has focus.
  const choices = [
    {
      title: "Continue with GitHub",
      icon: <GitHubIcon size={18} fill="currentColor" stroke="none" />,
      sub: "Sign in, then pick one of your repositories",
      run: () => {
        setHost("github.com");
        go("signin");
      },
    },
    {
      title: "Continue with GitLab",
      icon: <GitLabIcon size={18} fill="currentColor" stroke="none" />,
      sub: "Sign in to gitlab.com, then pick a project",
      run: () => {
        setHost("gitlab.com");
        go("signin");
      },
    },
    {
      title: "Bitbucket or another host",
      icon: <GitIcon size={18} fill="currentColor" stroke="none" />,
      sub: "Any git server, by its address",
      run: () => {
        setOtherHost(true);
        go("repository");
      },
    },
    {
      title: OPEN_FOLDER,
      icon: <FolderIcon size={18} />,
      sub: OPEN_FOLDER_SUB,
      run: () => go("local"),
    },
  ];
  useCommands(
    choices.map((c, i) => ({
      id: `onboarding.welcome.${i + 1}`,
      title: c.title,
      keys: String(i + 1),
      enabled: step === "welcome",
      palette: false,
      run: c.run,
    })),
  );
  useEffect(() => {
    const box = stageRef.current?.closest<HTMLElement>(".as-flow");
    if (box) box.scrollTop = 0;
  }, [step]);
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
    // From the app, Back leaves the flow. On a first run there is nothing to leave to, so it goes
    // back to the welcome, even with a signed-in account.
    if (step === "repository") return entry === "app" && github ? onClose?.() : go("welcome");
    if (step === "setup") return go("repository");
    if (step === "adding") {
      if (job.status === "running") cancel();
      else {
        reset();
        go(choice ? "setup" : "repository");
      }
    } else if (step === "signin") go("welcome");
    else if (step === "notify") go("found");
    else if (step === "welcome") onClose?.();
  };

  return (
    <CancelContext.Provider value={onClose ?? null}>
      <FooterHostContext.Provider value={page ? footer : null}>
        <StepFlow
          step={step}
          onBack={back}
          backEnabled={step !== "found" && step !== "intro"}
          className={`as-flow${entry === "first-run" ? " as-page" : ""}`}
        >
          <main className="as-stage" ref={stageRef}>
            {step === "intro" ? (
              <IntroStep onStart={() => go("welcome")} />
            ) : (
              <div
                className="as-guide"
                data-entry={entry}
                data-map={step === "welcome" || step === "notify" ? "off" : "on"}
              >
                {/* The picture belongs to the full page; the in-app dialog stays plain. */}
                {step !== "welcome" && step !== "notify" && entry === "first-run" && (
                  <StepMap step={step} variant="side" local={added?.kind === "local"} />
                )}
                <div className="as-pane">
                  {page && DOT[step] >= 0 && step !== "found" && (
                    <div className="as-pane-head">
                      <StepDots at={DOT[step]} />
                    </div>
                  )}
                  <div className="as-card" key={step} data-step={step}>
                    {!page && DOT[step] >= 0 && step !== "found" && (
                      <div className="as-shtop">
                        <StepDots at={DOT[step]} />
                      </div>
                    )}
                    {step === "welcome" && (
                      <section className="as-step as-welcome" aria-labelledby="as-welcome-title">
                        {entry === "first-run" && <WelcomeScene />}
                        <h1 id="as-welcome-title" tabIndex={-1} className="as-focus">
                          Write for your site, straight into its repository
                        </h1>
                        <p className="as-lede">
                          Connect your git host, pick your repository, and start writing.
                        </p>
                        <div className="as-works">
                          <span className="as-works-label">Works with</span>
                          <div className="as-works-list" role="list" aria-label="Works with">
                            {GENERATORS.map(({ name, Mark }) => (
                              <span key={name} role="listitem">
                                <Badge state="neutral" size="md">
                                  <span className="as-works-mark">
                                    <Mark size={14} fill="currentColor" stroke="none" />
                                  </span>
                                  {name}
                                </Badge>
                              </span>
                            ))}
                          </div>
                        </div>
                        {/* The four ways in are equal: arrows move between them, Enter chooses the
                            focused one, and no one of them is the default. */}
                        <NavigationList className="as-choices" itemSelector="button" columns={2}>
                          {choices.map((c, i) => (
                            <RowButton
                              key={c.title}
                              appearance="card"
                              buttonRef={i === 0 ? firstChoice : undefined}
                              onPress={c.run}
                            >
                              <span className="as-choice-head">
                                <span className="as-choice-title">
                                  {c.icon}
                                  <strong>{c.title}</strong>
                                </span>
                                <span className="as-choice-key">
                                  <Kbd aria-hidden>{i + 1}</Kbd>
                                </span>
                              </span>
                              <small>{c.sub}</small>
                            </RowButton>
                          ))}
                        </NavigationList>
                        <StepActions>
                          <CancelAction />
                        </StepActions>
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
                    {step === "notify" && added && (
                      <NotifyStep bridge={bridge} onContinue={() => onOpen(added)} />
                    )}
                    {step === "found" && added && (
                      <FoundStep
                        bridge={bridge}
                        site={added}
                        onOpen={() => (askNotify ? go("notify") : onOpen(added))}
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
                  {page && <footer className="as-pane-foot" ref={setFooter} />}
                </div>
              </div>
            )}
          </main>
        </StepFlow>
      </FooterHostContext.Provider>
    </CancelContext.Provider>
  );
}
