import { useEffect, useRef, useState } from "react";
import type { Command, ContextHandle } from "../registry";
import { useCommandContext } from "./CommandProvider";

/**
 * Registers this component's commands while it is mounted. A component that
 * first rendered later wins a shared shortcut: a child over its parent (React
 * renders parents first, even when they mount together), a dialog opened later
 * over the screen. New `run` closures are picked up without re-registering.
 */
export function useCommands(commands: Command[]): void {
  const { registry } = useCommandContext("useCommands");
  const latest = useRef(commands);
  latest.current = commands;
  const handle = useRef<ContextHandle | null>(null);
  // Taken during the first render, so parents rank below their children.
  const [rank] = useState(() => registry.nextRank());

  // What the registry needs to know about; run is read through `latest`.
  const sig = JSON.stringify(
    commands.map(({ id, title, keys, group, enabled, allowInInputs, preventDefault }) => [
      id,
      title,
      keys,
      group,
      enabled,
      allowInInputs,
      preventDefault,
    ]),
  );

  useEffect(() => {
    // By position, not id: sig changes whenever order or length does, which rebuilds this.
    const wrapped = (JSON.parse(sig) as unknown[][]).map((_, i): Command => ({
      ...latest.current[i],
      run: () => latest.current[i]?.run(),
    }));
    if (!handle.current) handle.current = registry.add(wrapped, rank);
    else handle.current.update(wrapped);
  }, [registry, sig, rank]);

  useEffect(
    () => () => {
      handle.current?.remove();
      handle.current = null;
    },
    [registry],
  );
}
