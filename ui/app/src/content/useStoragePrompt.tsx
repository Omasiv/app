import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import type { Bridge } from "@pressroom/bridge";
import { ChooseStorage } from "../settings/ChooseStorage";

/**
 * Asks which object storage a media target should use on this device. `ask`
 * resolves true once one is chosen and false if the person backs out (or the
 * screen closes); several asks for one target share a single dialog. Render
 * `dialog` somewhere in the screen.
 */
export function useStoragePrompt(
  bridge: Bridge,
  siteId: string,
): { ask(target: string): Promise<boolean>; dialog: ReactNode } {
  const [target, setTarget] = useState<string | null>(null);
  const waiting = useRef(new Map<string, { p: Promise<boolean>; done(ok: boolean): void }>());
  useEffect(
    () => () => {
      for (const w of [...waiting.current.values()]) w.done(false);
    },
    [],
  );
  const ask = useCallback((t: string): Promise<boolean> => {
    const open = waiting.current.get(t);
    if (open) return open.p;
    let done: (ok: boolean) => void = () => {};
    const p = new Promise<boolean>((resolve) => {
      done = (ok) => {
        waiting.current.delete(t);
        setTarget((cur) => (cur === t ? ([...waiting.current.keys()][0] ?? null) : cur));
        resolve(ok);
      };
    });
    waiting.current.set(t, { p, done });
    setTarget((cur) => cur ?? t);
    return p;
  }, []);
  const dialog = target ? (
    <ChooseStorage
      key={target}
      bridge={bridge}
      siteId={siteId}
      media={target}
      onDone={(ok) => waiting.current.get(target)?.done(ok)}
    />
  ) : null;
  return { ask, dialog };
}
