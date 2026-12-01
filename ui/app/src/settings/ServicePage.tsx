import type { ReactNode } from "react";
import { Button, Notice } from "@omasiv/components";
import { SkelRows } from "../loading";

export interface ServicePageProps {
  title: string;
  /** One line, under the title. */
  help: string;
  /** The header button: "Add account", "Add storage". */
  addLabel: string;
  /** Opens the service's add dialog. */
  onAdd(): void;
  /** The empty state's heading: "No Bluesky account yet". */
  emptyTitle: string;
  /** The empty state's sentence: what the service is for and what adding one unlocks. */
  emptyText: string;
  count: number;
  loaded: boolean;
  error?: string;
  /** The rows, shown only when there is at least one. */
  children: ReactNode;
}

/**
 * One service's page, in two layouts. With accounts: the title and help, the Add button in the
 * header, then the list. With none: the title and help, then a centred empty state whose single
 * call to action is Add, with no header button.
 */
export function ServicePage(p: ServicePageProps) {
  if (p.error || !p.loaded || p.count > 0)
    return (
      <section className="svc" aria-label={p.title}>
        <header className="svc-head">
          <div>
            <h2 className="svc-title">{p.title}</h2>
            <p className="svc-help">{p.help}</p>
          </div>
          {p.loaded && (
            <Button variant="primary" onPress={p.onAdd}>
              {p.addLabel}
            </Button>
          )}
        </header>
        {p.error ? (
          <Notice kind="error">{p.error}</Notice>
        ) : !p.loaded ? (
          <SkelRows />
        ) : (
          <div className="svc-list">{p.children}</div>
        )}
      </section>
    );
  return (
    <section className="svc svc-none" aria-label={p.title}>
      <header className="svc-head">
        <div>
          <h2 className="svc-title">{p.title}</h2>
          <p className="svc-help">{p.help}</p>
        </div>
      </header>
      <div className="svc-empty">
        <h3 className="svc-empty-title">{p.emptyTitle}</h3>
        <p className="svc-empty-text">{p.emptyText}</p>
        <Button variant="primary" onPress={p.onAdd}>
          {p.addLabel}
        </Button>
      </div>
    </section>
  );
}
