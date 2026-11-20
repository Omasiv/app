import { useCallback, useEffect, useRef, useState } from "react";
import { errorText, isOffline, type AddSiteRequest, type Bridge, type SiteSummary } from "@pressroom/bridge";

/** Why adding a site failed, in the terms the person can act on. */
export type FailureKind = "not-installed" | "no-access" | "offline" | "token" | "other";

export interface Failure {
  kind: FailureKind;
  title: string;
  text: string;
  /** Where to install the GitHub App, when that is the fix. */
  installUrl?: string;
}

/** Sorts the core's error into the few failures the Add site flow explains. `usedToken`: an access token was typed for this host. */
export function failureOf(e: unknown, usedToken: boolean): Failure {
  const text = errorText(e);
  if (isOffline(e)) return { kind: "offline", title: "You're offline", text: "Adding a site needs a connection. What you chose is kept." };
  if (/app is not installed/i.test(text)) {
    const url = /install it at (https?:\/\/[^\s,;)]+)/i.exec(text)?.[1];
    const repo = /^(\S+) was not found|installed on (\S+?)[,;]/i.exec(text);
    const name = repo?.[1] ?? repo?.[2] ?? "this repository";
    return { kind: "not-installed", title: `Couldn't add: the app isn't installed on ${name}.`, text: "Install the app on this repository on GitHub, then try again. Only the repositories you choose are shared.", installUrl: url };
  }
  if (/sign-in failed or required|401|403|authentication|denied/i.test(text)) {
    return usedToken
      ? { kind: "token", title: "The host rejected the access token", text: "Check the token has permission to read and write this repository, then try again." }
      : { kind: "no-access", title: "No access to this repository", text: "Your account can't read it. Check the address, or sign in with an account that can." };
  }
  return { kind: "other", title: "Couldn't add the site", text };
}

export type JobStatus = "idle" | "running" | "cancelled" | "failed" | "done";

export interface AddJob {
  status: JobStatus;
  /** The core's step: validating, cloning, checking, registering. */
  phase: string;
  /** What the person sees it called while it runs. */
  label: string;
  request?: AddSiteRequest;
  site?: SiteSummary;
  failure?: Failure;
}

const idle: AddJob = { status: "idle", phase: "", label: "" };

/** Adding a site: runs the clone, follows its steps and can be cancelled. One at a time. */
export function useAddJob(bridge: Bridge, onAdded?: (site: SiteSummary) => void) {
  const [job, setJob] = useState<AddJob>(idle);
  const abort = useRef<AbortController | null>(null);
  const alive = useRef(true);
  const last = useRef<{ request: AddSiteRequest; label: string; usedToken: boolean } | null>(null);
  const added = useRef(onAdded);
  added.current = onAdded;
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);

  const start = useCallback(
    async (request: AddSiteRequest, label: string, usedToken = false): Promise<SiteSummary | null> => {
      last.current = { request, label, usedToken };
      const ctl = new AbortController();
      abort.current = ctl;
      const set = (patch: Partial<AddJob>) => alive.current && abort.current === ctl && setJob((j) => ({ ...j, ...patch }));
      setJob({ status: "running", phase: "validating", label, request });
      const stop = bridge.onCloneProgress(request.operationId, (p) => set({ phase: p.phase }));
      try {
        const site = await bridge.addSiteTracked(request, ctl.signal);
        set({ status: "done", phase: "completed", site });
        added.current?.(site);
        return site;
      } catch (e) {
        if (ctl.signal.aborted) set({ status: "cancelled", phase: "cancelled" });
        else set({ status: "failed", phase: "failed", failure: failureOf(e, usedToken) });
        return null;
      } finally {
        stop();
      }
    },
    [bridge],
  );
  /** Try the same add again. */
  const retry = useCallback(() => {
    const l = last.current;
    return l ? start({ ...l.request, operationId: crypto.randomUUID() }, l.label, l.usedToken) : Promise.resolve(null);
  }, [start]);
  const cancel = useCallback(() => abort.current?.abort(), []);
  const reset = useCallback(() => {
    abort.current = null;
    setJob(idle);
  }, []);
  return { job, start, cancel, reset, retry };
}
