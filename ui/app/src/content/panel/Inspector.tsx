import type { ReactNode } from "react";
import { Tabs } from "@pressroom/components";
import { outline, OutlinePanel } from "@pressroom/editor";
import type { EntryLinks, EntryRef } from "@pressroom/bridge";
import { LinksPanel } from "./LinksPanel";

export type InspectorTab = "preview" | "outline" | "links" | "relations" | "history";

const TABS: { id: InspectorTab; label: string }[] = [
  { id: "preview", label: "Preview" },
  { id: "outline", label: "Outline" },
  { id: "links", label: "Links" },
  { id: "relations", label: "Relations" },
  { id: "history", label: "History" },
];

export interface InspectorProps {
  tab: InspectorTab;
  onTab(tab: InspectorTab): void;
  body: string;
  /** The line the editor cursor is on; its heading is marked in the outline. */
  currentLine?: number;
  links: EntryLinks | null;
  linksError?: string;
  /** Moves the editor to a body line. */
  onReveal(line: number): void;
  onOpenEntry(ref: EntryRef, line?: number): void;
  /** What the Preview tab shows. */
  preview: ReactNode;
  relations: ReactNode;
  history: ReactNode;
}

/** The panel beside the editor: preview, outline and links of the entry being edited. */
export function Inspector({
  tab,
  onTab,
  body,
  currentLine,
  links,
  linksError,
  onReveal,
  onOpenEntry,
  preview,
  relations,
  history,
}: InspectorProps) {
  const broken = links
    ? links.outgoing.filter((l) => l.status !== "ok" && l.status !== "unchecked").length
    : 0;
  return (
    <div className="pr-inspector-in">
      <Tabs
        id="pr-insp"
        label="Inspector"
        surface="inset"
        value={tab}
        onChange={onTab}
        tabs={TABS.map((t) => ({
          value: t.id,
          label: t.label,
          count: t.id === "links" ? broken : undefined,
          alert: t.id === "links",
        }))}
      />
      <div
        id="pr-insp-panel"
        role="tabpanel"
        aria-labelledby={`pr-insp-tab-${tab}`}
        className="pr-inspector-body"
      >
        {tab === "preview" && preview}
        {tab === "outline" && (
          <OutlinePanel
            items={outline(body)}
            currentLine={currentLine}
            onSelect={(item) => onReveal(item.line)}
          />
        )}
        {tab === "relations" && relations}
        {tab === "history" && history}
        {tab === "links" && (
          <LinksPanel links={links} error={linksError} onOpen={onOpenEntry} onReveal={onReveal} />
        )}
      </div>
    </div>
  );
}
