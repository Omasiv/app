import { Button, IconButton } from "@pressroom/components";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import type { Bridge, SiteSummary } from "@pressroom/bridge";
import { useShell } from "../shell/ShellContext";
import { AddSiteFlow } from "./AddSiteFlow";
import { ADD_STEPS } from "./AddingStep";
import { useAddJob, type AddJob } from "./addJob";
import { Spinner } from "../loading";

export interface AddSiteApi {
  job: AddJob;
  start: ReturnType<typeof useAddJob>["start"];
  cancel(): void;
  reset(): void;
  retry: ReturnType<typeof useAddJob>["retry"];
  /** The "Add site" sheet over the app. */
  sheet: boolean;
  open(): void;
  openLocal(): void;
  close(): void;
}

const Ctx = createContext<AddSiteApi | null>(null);

/** The add in progress (if any) and the sheet that shows it; null outside the app. */
export const useAddSite = () => useContext(Ctx);

const stepLabel = (phase: string) =>
  ADD_STEPS.find((s) => s.id === phase)?.label.toLowerCase() ?? "";

/**
 * Adding a site outlives the screen that started it: the copy keeps going while you work, the new site's tile
 * and Home card turn, and a capsule says when it is ready. The sheet is the flow, opened over wherever you are.
 */
export function AddSiteProvider({ bridge, children }: { bridge: Bridge; children: ReactNode }) {
  const { accounts, setAccounts, sites, setSites, setSiteId, refreshSite, siteId, screen } =
    useShell();
  const jobs = useAddJob(bridge, (site) =>
    setSites((all) => (all.some((x) => x.id === site.id) ? all : [...all, site])),
  );
  const { job, reset } = jobs;
  const [sheet, setSheet] = useState<"add" | "local" | null>(null);
  const sheetRef = useRef<HTMLDivElement>(null);
  const open = useCallback(() => setSheet("add"), []);
  const openLocal = useCallback(() => setSheet("local"), []);
  const close = useCallback(() => setSheet(null), []);
  const api = useMemo<AddSiteApi>(
    () => ({ ...jobs, sheet: sheet !== null, open, openLocal, close }),
    [jobs, sheet, open, openLocal, close],
  );

  const openSite = useCallback(
    (site: SiteSummary) => {
      reset();
      setSheet(null);
      if (site.id === siteId) void refreshSite(site.id, true);
      else setSiteId(site.id);
    },
    [reset, siteId, refreshSite, setSiteId],
  );
  // A cancel made while the sheet is closed leaves nothing to show.
  useEffect(() => {
    if (job.status === "cancelled" && !sheet) reset();
  }, [job.status, sheet, reset]);
  useEffect(() => {
    if (!sheet) return;
    // Opening from a menu can leave focus on the menu trigger outside the modal. Focus the
    // first step after the menu has finished closing so Escape is handled by the flow.
    const timer = window.setTimeout(
      () => sheetRef.current?.querySelector<HTMLElement>(".as-focus")?.focus(),
      0,
    );
    return () => window.clearTimeout(timer);
  }, [sheet]);

  const away = screen.kind !== "onboarding";
  return (
    <Ctx.Provider value={api}>
      {children}
      {sheet && away && (
        <div
          ref={sheetRef}
          className="as-sheet"
          role="dialog"
          aria-modal="true"
          aria-label="Add site"
        >
          <div className="as-scrim" onClick={close} aria-hidden="true" />
          <AddSiteFlow
            bridge={bridge}
            accounts={accounts}
            sites={sites}
            entry="app"
            startLocal={sheet === "local"}
            onSignedIn={(a) => setAccounts([...accounts.filter((x) => x.id !== a.id), a])}
            onAdded={() => {}}
            onRemoved={(id) => setSites((all) => all.filter((x) => x.id !== id))}
            onOpen={openSite}
            onClose={close}
            backTo={screen.kind === "home" ? "Home" : sites.find((x) => x.id === siteId)?.name}
          />
        </div>
      )}
      {!sheet && away && job.status !== "idle" && job.status !== "cancelled" && (
        <div className="as-capsule" role="status" aria-live="polite" data-state={job.status}>
          {job.status === "running" && <Spinner size={16} />}
          <span className="as-capsule-text">
            {job.status === "running" && (
              <>
                Adding <strong>{job.label}</strong> · {stepLabel(job.phase)}
              </>
            )}
            {job.status === "done" && (
              <>
                <strong>{job.label}</strong> is ready
              </>
            )}
            {job.status === "failed" && (
              <>
                Couldn't add <strong>{job.label}</strong>
              </>
            )}
          </span>
          {job.status === "done" && job.site && (
            <Button variant="primary" onPress={() => openSite(job.site!)}>
              Open
            </Button>
          )}
          <Button onPress={open}>Show</Button>
          {job.status === "running" && <Button onPress={jobs.cancel}>Cancel</Button>}
          {job.status === "failed" && (
            <IconButton label="Dismiss" onPress={reset}>
              ✕
            </IconButton>
          )}
        </div>
      )}
    </Ctx.Provider>
  );
}
