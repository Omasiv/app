import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from "react";

/** How many saved items each Library filter holds; the sidebar shows them. */
export interface LibraryCounts {
  all: number;
  highlights: number;
  discussion: number;
  nocopy: number;
  hn: number;
  other: number;
}

interface Ctx {
  counts: LibraryCounts | null;
  set(c: LibraryCounts | null): void;
}

const CountsContext = createContext<Ctx | null>(null);

/** Lets the Library screen tell the sidebar its counts; without a provider (a screen on its own) it does nothing. */
export function LibraryCountsProvider({ children }: { children: ReactNode }) {
  const [counts, set] = useState<LibraryCounts | null>(null);
  const value = useMemo(() => ({ counts, set }), [counts]);
  return <CountsContext.Provider value={value}>{children}</CountsContext.Provider>;
}

export function useLibraryCounts(): LibraryCounts | null {
  return useContext(CountsContext)?.counts ?? null;
}

/** Publishes the counts while the screen is open. */
export function usePublishLibraryCounts(c: LibraryCounts | null): void {
  const ctx = useContext(CountsContext);
  const sig = c ? JSON.stringify(c) : "";
  useEffect(() => {
    ctx?.set(c);
    return () => ctx?.set(null);
  }, [sig]); // eslint-disable-line react-hooks/exhaustive-deps
}
