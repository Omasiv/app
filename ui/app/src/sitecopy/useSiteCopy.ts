import { useCallback, useEffect, useRef, useState } from "react";
import type {
  Bridge,
  SiteCopyChoices,
  SiteCopyPlan,
  SiteCopyReview,
  SiteCopyResult,
  SiteCopySource,
} from "@pressroom/bridge";

export const SITE_COPY_PENDING_KEY = "site-copy-pending-v1";
export const SITE_COPY_HISTORY_KEY = "site-copy-history-v1";
export const SITE_COPY_RESUME_KEY = "site-copy-resume-v1";
type Pending = {
  operationId: string;
  source: SiteCopySource;
  destinationSiteId: string;
  payloadDigest?: string;
};
const uuid = () => {
  if (globalThis.crypto?.randomUUID) return globalThis.crypto.randomUUID();
  const bytes = new Uint8Array(16);
  if (globalThis.crypto?.getRandomValues) globalThis.crypto.getRandomValues(bytes);
  else for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256);
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
};
const digest = (text: string) => {
  let h = 2166136261;
  for (let i = 0; i < text.length; i++) h = Math.imul(h ^ text.charCodeAt(i), 16777619);
  return (h >>> 0).toString(16);
};

export function useSiteCopy(
  bridge: Bridge,
  preferences?: { get(key: string): string | null; set(key: string, value: string): void },
) {
  const [plan, setPlan] = useState<SiteCopyPlan | null>(null);
  const [review, setReview] = useState<SiteCopyReview | null>(null);
  const [choices, setChoices] = useState<SiteCopyChoices | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [result, setResult] = useState<SiteCopyResult | null>(null);
  const [history, setHistory] = useState<Pending[]>(() => {
    try {
      return JSON.parse(preferences?.get(SITE_COPY_HISTORY_KEY) ?? "[]") as Pending[];
    } catch {
      return [];
    }
  });
  const [historyResults, setHistoryResults] = useState<Record<string, SiteCopyResult>>({});
  const [pending, setPending] = useState<Pending | null>(() => {
    try {
      return JSON.parse(preferences?.get(SITE_COPY_PENDING_KEY) ?? "null") as Pending | null;
    } catch {
      return null;
    }
  });
  const generation = useRef(0);
  const operation = useRef<{ id: string; digest: string } | null>(null);
  const currentPlan = useRef<SiteCopyPlan | null>(null);
  const currentChoices = useRef<SiteCopyChoices | null>(null);
  const [authorizedDigest, setAuthorizedDigest] = useState("");
  const creating = useRef(false);

  useEffect(() => {
    if (!pending) return;
    let live = true;
    void bridge.getSiteCopyOperation(pending.operationId).then(
      (r) => live && setResult(r),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, pending]);
  useEffect(() => {
    let live = true;
    void Promise.all(
      history.map(
        async (item) =>
          [
            item.operationId,
            await bridge.getSiteCopyOperation(item.operationId).catch(() => null),
          ] as const,
      ),
    ).then((items) => {
      if (live)
        setHistoryResults(
          Object.fromEntries(
            items.filter((item): item is readonly [string, SiteCopyResult] => item[1] !== null),
          ),
        );
    });
    return () => {
      live = false;
    };
  }, [bridge, history]);

  const prepare = useCallback(
    async (
      source: SiteCopySource,
      destination: { siteId: string; collection: string },
      preserveChoices = false,
      seedChoices?: Partial<SiteCopyChoices>,
    ): Promise<boolean> => {
      const n = ++generation.current;
      const oldPlan = currentPlan.current;
      const oldChoices = currentChoices.current ?? (seedChoices as SiteCopyChoices | null);
      setBusy(true);
      setError("");
      setReview(null);
      setResult(null);
      setPlan(null);
      setChoices(null);
      try {
        const p = await bridge.prepareSiteCopy({ source, destination });
        if (n !== generation.current) return false;
        const initial: SiteCopyChoices = {
          slug:
            p.source.entry.path
              .split("/")
              .at(-1)
              ?.replace(/\.[^.]+$/, "") ?? "copy",
          mappings: p.suggestedMappings,
          fields: structuredClone(p.initialFields),
          omitted: [],
          media: p.mediaGroups.map((g) => ({ groupId: g.id, action: "keep" })),
          canonicalField: [],
          acknowledge: [],
        };
        if (
          preserveChoices &&
          (!oldPlan ||
            (oldPlan.destination.siteId === destination.siteId &&
              oldPlan.destination.collection === destination.collection &&
              oldPlan.source.entry.path === source.entry.path)) &&
          oldChoices
        ) {
          const sourcePaths = new Set(p.sourceFields.map((field) => JSON.stringify(field.path)));
          const destinationPaths = new Set(
            p.destinationFields
              .flatMap((field) => {
                const paths: string[][] = [];
                const walk = (fields: typeof p.destinationFields, prefix: string[] = []) =>
                  fields.forEach((f) => {
                    const path = [...prefix, f.name];
                    if (f.type === "object" && f.fields?.length) walk(f.fields, path);
                    else paths.push(path);
                  });
                walk([field]);
                return paths;
              })
              .map((path) => JSON.stringify(path)),
          );
          const targetById = new Map(p.mediaGroups.map((g) => [g.id, g]));
          initial.slug = oldChoices.slug;
          initial.mappings = oldChoices.mappings.filter(
            (m) =>
              sourcePaths.has(JSON.stringify(m.sourcePath)) &&
              destinationPaths.has(JSON.stringify(m.destinationPath)),
          );
          initial.omitted = oldChoices.omitted.filter((path) =>
            sourcePaths.has(JSON.stringify(path)),
          );
          initial.fields = Object.fromEntries(
            Object.entries(oldChoices.fields).filter(([path]) =>
              destinationPaths.has(JSON.stringify(path.split("."))),
            ),
          );
          initial.media = oldChoices.media.flatMap((choice) => {
            const group = targetById.get(choice.groupId);
            if (!group) return [];
            const target = group.eligibleTargets.find(
              (item) => item.name === choice.target && item.storage === group.sourceStorage,
            );
            return [{ ...choice, ...(target ? {} : { target: undefined }) }];
          });
          initial.canonicalField = destinationPaths.has(JSON.stringify(oldChoices.canonicalField))
            ? oldChoices.canonicalField
            : [];
          initial.acknowledge =
            oldPlan && oldPlan.sourceRev === p.sourceRev
              ? oldChoices.acknowledge.filter((id) =>
                  p.diagnostics.some((d) => d.id === id && d.severity === "warning"),
                )
              : [];
        }
        currentPlan.current = p;
        currentChoices.current = initial;
        setPlan(p);
        setChoices(initial);
        const r = await bridge.reviewSiteCopy({ plan: p, choices: initial });
        if (n === generation.current) {
          setReview(r);
          return true;
        }
        return false;
      } catch (e) {
        if (n === generation.current) setError(String(e));
        return false;
      } finally {
        if (n === generation.current) setBusy(false);
      }
    },
    [bridge],
  );

  const update = useCallback(
    async (next: SiteCopyChoices) => {
      setChoices(next);
      currentChoices.current = next;
      setReview(null);
      const p = plan;
      if (!p) return;
      const n = ++generation.current;
      setBusy(true);
      setError("");
      try {
        const r = await bridge.reviewSiteCopy({ plan: p, choices: next });
        if (n === generation.current) setReview(r);
      } catch (e) {
        if (n === generation.current) setError(String(e));
      } finally {
        if (n === generation.current) setBusy(false);
      }
    },
    [bridge, plan],
  );

  const requestedDigest =
    plan && choices && review ? digest(JSON.stringify([plan.token, choices, review.token])) : "";
  const previousDigest = operation.current?.digest ?? pending?.payloadDigest ?? "";
  const newOperationNotice =
    !!requestedDigest &&
    !!previousDigest &&
    requestedDigest !== previousDigest &&
    authorizedDigest !== requestedDigest;
  const confirmNewOperation = useCallback(() => {
    setAuthorizedDigest(requestedDigest);
  }, [requestedDigest]);
  const resumeOperation = useCallback(
    (operationId: string) => {
      const item = history.find((candidate) => candidate.operationId === operationId);
      if (!item) return;
      operation.current = item.payloadDigest
        ? { id: item.operationId, digest: item.payloadDigest }
        : null;
      setPending(item);
      try {
        preferences?.set(SITE_COPY_PENDING_KEY, JSON.stringify(item));
      } catch {
        /* recovery is best effort */
      }
    },
    [history, preferences],
  );

  const create = useCallback(async () => {
    if (!plan || !choices || !review?.canCreate || busy || creating.current) return null;
    creating.current = true;
    const payloadDigest = digest(JSON.stringify([plan.token, choices, review.token]));
    const previous =
      operation.current ??
      (pending?.payloadDigest ? { id: pending.operationId, digest: pending.payloadDigest } : null);
    const changed = !!previous && previous.digest !== payloadDigest;
    if (changed && authorizedDigest !== payloadDigest) {
      creating.current = false;
      return null;
    }
    const operationState = previous && !changed ? previous : { id: uuid(), digest: payloadDigest };
    const id = operationState.id;
    operation.current = operationState;
    const nextPending: Pending = {
      operationId: id,
      source: plan.source,
      destinationSiteId: plan.destination.siteId,
      payloadDigest,
    };
    if (changed && pending && pending.operationId !== id) {
      const nextHistory = [
        ...history.filter((item) => item.operationId !== pending.operationId),
        pending,
      ];
      setHistory(nextHistory);
      try {
        preferences?.set(SITE_COPY_HISTORY_KEY, JSON.stringify(nextHistory));
      } catch {
        /* recovery is best effort */
      }
    }
    try {
      preferences?.set(SITE_COPY_PENDING_KEY, JSON.stringify(nextPending));
    } catch {
      /* recovery is best effort */
    }
    setPending(nextPending);
    setBusy(true);
    setError("");
    try {
      const r = await bridge.createSiteCopy({
        operationId: id,
        plan,
        choices,
        reviewToken: review.token,
      });
      setResult(r);
      if (r.state === "draft" && r.draft) {
        try {
          preferences?.set(SITE_COPY_PENDING_KEY, "null");
        } catch {
          /* recovery is best effort */
        }
        setPending(null);
        operation.current = null;
        return r;
      }
      setError(
        r.diagnostics.map((d) => d.message).join(" ") ||
          `Copy is ${r.state}; retry or inspect its operation status.`,
      );
      return null;
    } catch (e) {
      try {
        const recovered = await bridge.getSiteCopyOperation(id);
        setResult(recovered);
        if (recovered.state === "draft" && recovered.draft) {
          try {
            preferences?.set(SITE_COPY_PENDING_KEY, "null");
          } catch {
            /* recovery is best effort */
          }
          setPending(null);
          operation.current = null;
          return recovered;
        }
      } catch {
        /* retain the UUID for retry */
      }
      setError(String(e));
      return null;
    } finally {
      creating.current = false;
      setBusy(false);
    }
  }, [authorizedDigest, bridge, busy, choices, history, pending, plan, preferences, review]);

  const reset = useCallback(() => {
    generation.current++;
    operation.current = null;
    currentPlan.current = null;
    currentChoices.current = null;
    setPlan(null);
    setReview(null);
    setChoices(null);
    setResult(null);
    setError("");
  }, []);
  return {
    plan,
    review,
    choices,
    busy,
    error,
    result,
    pending,
    history,
    historyResults,
    resumeOperation,
    newOperationNotice,
    confirmNewOperation,
    prepare,
    update,
    create,
    reset,
  };
}
