import { Kbd } from "@pressroom/components";
import { formatKeys, useCommandList, usePlatform } from "@pressroom/commands";

/** A shortcut as separate keycaps: "⌘⇧S" reads as ⌘ ⇧ S, "Ctrl+Shift+S" as Ctrl Shift S. */
function Keys({ text }: { text: string }) {
  const caps = text.includes("+") ? text.split("+") : [...text];
  return (
    <span className="pr-keys" aria-label={text}>
      {caps.map((k, i) => (
        <Kbd key={i} cap aria-hidden>
          {k}
        </Kbd>
      ))}
    </span>
  );
}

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
    <div className="pr-module pr-set-card pr-shortcuts">
      {groups.map((g) => (
        <section key={g} className="pr-sc-group" aria-label={g}>
          <h4>{g}</h4>
          <dl>
            {commands
              .filter((c) => (c.group ?? "Other") === g)
              .map((c) => (
                <div key={c.id} className="pr-sc-row">
                  <dt>{c.title}</dt>
                  <dd>
                    <Keys text={formatKeys(c.keys!, platform)} />
                  </dd>
                </div>
              ))}
          </dl>
        </section>
      ))}
    </div>
  );
}
