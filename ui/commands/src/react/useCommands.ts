import { useEffect, useRef } from "react";
import type { Command, ContextHandle } from "../registry";
import { useCommandContext } from "./CommandProvider";

/**
 * Registers this component's commands while it is mounted. Contexts registered
 * later win a shared shortcut (React runs effects children-first, then in order).
 * New `run` closures are picked up without re-registering.
 */
export function useCommands(commands: Command[]): void {
  const { registry } = useCommandContext("useCommands");
  const latest = useRef(commands);
  latest.current = commands;
  const handle = useRef<ContextHandle | null>(null);

  // What the registry needs to know about; run is read through `latest`.
  const sig = JSON.stringify(commands.map(({ id, title, keys, group, enabled, allowInInputs }) => [id, title, keys, group, enabled, allowInInputs]));

  useEffect(() => {
    const wrapped = (JSON.parse(sig) as unknown[][]).map((_, i): Command => {
      const c = latest.current[i];
      return { ...c, run: () => latest.current.find((x) => x.id === c.id)?.run() };
    });
    if (!handle.current) handle.current = registry.add(wrapped);
    else handle.current.update(wrapped);
  }, [registry, sig]);

  useEffect(
    () => () => {
      handle.current?.remove();
      handle.current = null;
    },
    [registry],
  );
}
