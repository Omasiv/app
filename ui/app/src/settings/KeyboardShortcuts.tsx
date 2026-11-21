import { formatKeys, useCommandList, usePlatform } from "@pressroom/commands";

/** Every shortcut that is in effect, by group. They change with the screen, so this is what is on now. */
export function KeyboardShortcuts() {
  const platform = usePlatform();
  const commands = useCommandList().filter((c) => c.keys && c.enabled !== false);
  const groups = [...new Set(commands.map((c) => c.group ?? "Other"))];
  if (commands.length === 0)
    return (
      <div className="pr-module pr-set-card">
        <p className="pr-muted">No shortcuts on this screen.</p>
      </div>
    );
  return (
    <div className="pr-module pr-rows">
      {groups.map((g) => (
        <div key={g}>
          <p className="pr-row-note pr-group-title">{g}</p>
          {commands
            .filter((c) => (c.group ?? "Other") === g)
            .map((c) => (
              <div key={c.id} className="pr-row-item">
                <span className="pr-row-main">{c.title}</span>
                <kbd className="pr-kbd-badge">{formatKeys(c.keys!, platform)}</kbd>
              </div>
            ))}
        </div>
      ))}
    </div>
  );
}
