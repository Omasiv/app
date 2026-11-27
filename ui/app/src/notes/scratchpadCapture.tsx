import { createContext, useCallback, useContext, useMemo, useRef, type ReactNode } from "react";
import type { Bridge } from "@pressroom/bridge";

type Appender = (body: string) => Promise<void>;

interface ScratchpadCaptureContextValue {
  registerAppender(appender: Appender): () => void;
  append(body: string): Promise<void>;
}

const ScratchpadCaptureContext = createContext<ScratchpadCaptureContextValue | null>(null);

function appendMarkdown(current: string, addition: string): string {
  const text = addition.trim();
  if (!text) throw new Error("Write something before adding it to the Scratchpad.");
  if (!current) return `${text}\n`;
  const separator = current.endsWith("\n\n") ? "" : current.endsWith("\n") ? "\n" : "\n\n";
  return `${current}${separator}${text}\n`;
}

export function ScratchpadCaptureProvider({
  bridge,
  children,
}: {
  bridge: Bridge;
  children: ReactNode;
}) {
  const active = useRef<Appender | null>(null);
  const registerAppender = useCallback((appender: Appender) => {
    active.current = appender;
    return () => {
      if (active.current === appender) active.current = null;
    };
  }, []);
  const append = useCallback(
    async (body: string) => {
      const mounted = active.current;
      if (mounted) return mounted(body);
      const scratchpad = await bridge.getScratchpad();
      await bridge.saveScratchpad(scratchpad.revision, appendMarkdown(scratchpad.body, body));
    },
    [bridge],
  );
  const value = useMemo(() => ({ registerAppender, append }), [registerAppender, append]);
  return (
    <ScratchpadCaptureContext.Provider value={value}>{children}</ScratchpadCaptureContext.Provider>
  );
}

export function useScratchpadCapture(): ScratchpadCaptureContextValue {
  const value = useContext(ScratchpadCaptureContext);
  if (!value) throw new Error("useScratchpadCapture outside ScratchpadCaptureProvider");
  return value;
}

export function appendScratchpadMarkdown(current: string, addition: string): string {
  return appendMarkdown(current, addition);
}
