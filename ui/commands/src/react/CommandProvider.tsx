import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { createRegistry, type Registry } from "../registry";
import { attachKeys } from "../web/listener";
import { detectPlatform } from "../web/platform";

interface Ctx {
  registry: Registry;
  platform: "mac" | "other";
}
const CommandCtx = createContext<Ctx | null>(null);

export function useCommandContext(hook: string): Ctx {
  const v = useContext(CommandCtx);
  if (!v) throw new Error(`${hook} needs a CommandProvider`);
  return v;
}

export interface CommandProviderProps {
  children: ReactNode;
  /** Where key presses are heard; the window by default (after the document's own handlers). */
  target?: Window | Document | Element;
}

/** Holds the commands and the one key listener for all shortcuts. */
export function CommandProvider({ children, target }: CommandProviderProps) {
  const [value] = useState<Ctx>(() => ({ registry: createRegistry(), platform: detectPlatform() }));
  useEffect(() => attachKeys(target, value.registry, value.platform), [target, value]);
  return <CommandCtx.Provider value={value}>{children}</CommandCtx.Provider>;
}

/** "mac" or "other", for showing shortcuts. */
export function usePlatform(): "mac" | "other" {
  return useCommandContext("usePlatform").platform;
}
