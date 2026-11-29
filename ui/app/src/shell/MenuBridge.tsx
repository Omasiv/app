import { useCommandList } from "@omasiv/commands";
import { useEffect, useMemo, useRef } from "react";

/** The desktop shell's menu bar, as seen from the page: what it needs of the bridge. */
export interface MenuBridgeApi {
  /** Desktop: a menu item was chosen; `id` is the id of a registered command. */
  onMenuCommand?(callback: (id: string) => void): () => void;
  /** Desktop: the commands available now, so the menu greys out the rest. */
  setMenuEnabled?(ids: string[]): void;
}

/**
 * Connects the native menu to the command registry: a chosen item runs its command, and the
 * menu is told which commands are in effect (the current screen's, plus the app's).
 */
export function MenuBridge({ bridge }: { bridge: MenuBridgeApi }) {
  const commands = useCommandList();
  const byId = useRef(new Map<string, () => void | Promise<void>>());
  byId.current = new Map(commands.map((c) => [c.id, c.run]));
  const ids = useMemo(() => commands.map((c) => c.id).sort(), [commands]);
  const key = ids.join("\n");

  useEffect(() => bridge.onMenuCommand?.((id) => void byId.current.get(id)?.()), [bridge]);
  useEffect(() => {
    bridge.setMenuEnabled?.(key ? key.split("\n") : []);
  }, [bridge, key]);
  return null;
}
