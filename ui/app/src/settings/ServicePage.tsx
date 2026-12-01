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
  /** Shown when the list has loaded and is empty. */
  emptyText: string;
  count: number;
  loaded: boolean;
  error?: string;
  /** The rows, shown only when there is at least one. */
  children: ReactNode;
}

/** One service's page: title, one line of help, the list, and the Add button in the header. */
export function ServicePage(p: ServicePageProps) {
  let body: ReactNode;
  if (p.error) body = <Notice kind="error">{p.error}</Notice>;
  else if (!p.loaded) body = <SkelRows />;
  else if (p.count === 0) body = <p className="svc-empty">{p.emptyText}</p>;
  else body = <div className="svc-list">{p.children}</div>;
  return (
    <section className="svc" aria-label={p.title}>
      <header className="svc-head">
        <div>
          <h2 className="svc-title">{p.title}</h2>
          <p className="svc-help">{p.help}</p>
        </div>
        <Button variant="primary" onPress={p.onAdd}>
          {p.addLabel}
        </Button>
      </header>
      {body}
    </section>
  );
}
