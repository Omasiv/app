import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import type { Subscription } from "@pressroom/bridge";

interface Ctx {
  sources: Subscription[] | null;
  set(s: Subscription[] | null): void;
}

const SourcesContext = createContext<Ctx | null>(null);

/** Lets the Reader screen tell the sidebar its subscriptions and unread counts; without a provider it does nothing. */
export function ReaderSourcesProvider({ children }: { children: ReactNode }) {
  const [sources, set] = useState<Subscription[] | null>(null);
  const value = useMemo(() => ({ sources, set }), [sources]);
  return <SourcesContext.Provider value={value}>{children}</SourcesContext.Provider>;
}

export function useReaderSources(): Subscription[] | null {
  return useContext(SourcesContext)?.sources ?? null;
}

/** Publishes the subscriptions while the Reader is open. */
export function usePublishReaderSources(s: Subscription[] | null): void {
  const ctx = useContext(SourcesContext);
  const sig = s ? JSON.stringify(s.map((x) => [x.id, x.title, x.folder, x.unread, x.error])) : "";
  useEffect(() => {
    ctx?.set(s);
    return () => ctx?.set(null);
  }, [sig]); // eslint-disable-line react-hooks/exhaustive-deps
}
