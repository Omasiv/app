import type { ReactNode } from "react";
import { outline, OutlinePanel } from "@pressroom/editor";
import type { EntryLinks, EntryRef } from "@pressroom/bridge";
import { LinksPanel } from "./LinksPanel";

export type InspectorTab = "preview" | "outline" | "links";

const TABS: { id: InspectorTab; label: string }[] = [
  { id: "preview", label: "Preview" },
  { id: "outline", label: "Outline" },
  { id: "links", label: "Links" },
];

export interface InspectorProps {
  tab: InspectorTab;
  onTab(tab: InspectorTab): void;
  body: string;
  links: EntryLinks | null;
  linksError?: string;
  /** Moves the editor to a body line. */
  onReveal(line: number): void;
  onOpenEntry(ref: EntryRef, line?: number): void;
  /** What the Preview tab shows. */
  preview: ReactNode;
}

/** The panel beside the editor: preview, outline and links of the entry being edited. */
export function Inspector({ tab, onTab, body, links, linksError, onReveal, onOpenEntry, preview }: InspectorProps) {
  const broken = links ? links.outgoing.filter((l) => l.status !== "ok" && l.status !== "unchecked").length : 0;
  return (
    <div className="pr-inspector-in">
      <div className="pr-seg" role="tablist" aria-label="Inspector">
        {TABS.map((t) => (
          <button key={t.id} type="button" role="tab" id={`pr-insp-${t.id}`} aria-selected={tab === t.id} aria-controls="pr-insp-panel" onClick={() => onTab(t.id)}>
            {t.label}
            {t.id === "links" && broken > 0 && <span className="pr-seg-count">{broken}</span>}
          </button>
        ))}
      </div>
      <div id="pr-insp-panel" role="tabpanel" aria-labelledby={`pr-insp-${tab}`} className="pr-inspector-body">
        {tab === "preview" && preview}
        {tab === "outline" && <OutlinePanel items={outline(body)} onSelect={(item) => onReveal(item.line)} />}
        {tab === "links" && <LinksPanel links={links} error={linksError} onOpen={onOpenEntry} onReveal={onReveal} />}
      </div>
    </div>
  );
}
