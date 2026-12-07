import type { ReactNode } from "react";
import type { EntryLinks, EntryRef } from "@omasiv/bridge";
import { LinksPanel } from "./LinksPanel";

export type InspectorTab = "preview" | "links" | "relations" | "history";

/** The panels the inspector shows. The editor's right rail picks one; the names label the panel. */
export const INSPECTOR_TABS: { id: InspectorTab; label: string }[] = [
  { id: "preview", label: "Preview" },
  { id: "links", label: "Links" },
  { id: "relations", label: "Relations" },
  { id: "history", label: "History" },
];

export interface InspectorProps {
  tab: InspectorTab;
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

/**
 * The panel beside the editor: preview, links, relations and history of the entry being edited.
 * The editor's right rail chooses the panel, so there is no tab strip here.
 */
export function Inspector({
  tab,
  links,
  linksError,
  onReveal,
  onOpenEntry,
  preview,
  relations,
  history,
}: InspectorProps) {
  return (
    <div className="pr-inspector-in">
      <div
        id="pr-insp-panel"
        role="region"
        aria-label={INSPECTOR_TABS.find((t) => t.id === tab)?.label}
        className="pr-inspector-body"
      >
        {tab === "preview" && preview}
        {tab === "relations" && relations}
        {tab === "history" && history}
        {tab === "links" && (
          <LinksPanel links={links} error={linksError} onOpen={onOpenEntry} onReveal={onReveal} />
        )}
      </div>
    </div>
  );
}
