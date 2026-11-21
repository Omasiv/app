import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import type { LibraryStatus, Subscription } from "@pressroom/bridge";

interface Ctx {
  sources: Subscription[] | null;
  repo: LibraryStatus | null;
  set(s: Subscription[] | null, repo: LibraryStatus | null): void;
}

const SourcesContext = createContext<Ctx | null>(null);

/** Lets the Reader screen tell the sidebar its subscriptions, unread counts and repository; without a provider it does nothing. */
export function ReaderSourcesProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<{
    sources: Subscription[] | null;
    repo: LibraryStatus | null;
  }>({ sources: null, repo: null });
  const value = useMemo(
    () => ({
      ...state,
      set: (sources: Subscription[] | null, repo: LibraryStatus | null) =>
        setState({ sources, repo }),
    }),
    [state],
  );
  return <SourcesContext.Provider value={value}>{children}</SourcesContext.Provider>;
}

export function useReaderSources(): Subscription[] | null {
  return useContext(SourcesContext)?.sources ?? null;
}

/** The Reader repository's setting while the Reader is open; null = not loaded or none. */
export function useReaderRepo(): LibraryStatus | null {
  return useContext(SourcesContext)?.repo ?? null;
}

/** Publishes the subscriptions and repository while the Reader is open. */
export function usePublishReaderSources(
  s: Subscription[] | null,
  repo: LibraryStatus | null = null,
): void {
  const ctx = useContext(SourcesContext);
  const sig = JSON.stringify([
    s ? s.map((x) => [x.id, x.title, x.folder, x.unread, x.error]) : null,
    repo,
  ]);
  useEffect(() => {
    ctx?.set(s, repo);
    return () => ctx?.set(null, null);
  }, [sig]); // eslint-disable-line react-hooks/exhaustive-deps
}
