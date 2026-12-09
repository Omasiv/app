import type { ReactNode } from "react";
import type { EntryLinks, EntryRef } from "@omasiv/bridge";
import { LinksPanel } from "./LinksPanel";

export type InspectorTab =
  "map" | "preview" | "checklist" | "crosspost" | "links" | "relations" | "info";

/** The panels the inspector shows. The editor's right rail picks one; the names label the panel. */
export const INSPECTOR_TABS: { id: InspectorTab; label: string }[] = [
  { id: "map", label: "Map" },
  { id: "preview", label: "Preview" },
  { id: "checklist", label: "Checklist" },
  { id: "crosspost", label: "Cross-post" },
  { id: "links", label: "Links" },
  { id: "relations", label: "Relations" },
  { id: "info", label: "Info" },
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
  checklist: ReactNode;
  /** Where the entry is cross-posted, and the posts it can still get. */
  crosspost: ReactNode;
  relations: ReactNode;
  /** Properties of the entry, and its earlier versions. */
  info: ReactNode;
  /** The research map of a planned idea, when the entry has one. */
  map?: ReactNode;
}

/**
 * The panel beside the editor: preview, checklist, links, relations and info of the entry being
 * edited. The editor's right rail chooses the panel, so there is no tab strip here.
 */
export function Inspector({
  tab,
  links,
  linksError,
  onReveal,
  onOpenEntry,
  preview,
  checklist,
  crosspost,
  relations,
  info,
  map,
}: InspectorProps) {
  return (
    <div className="pr-inspector-in">
      <div
        id="pr-insp-panel"
        role="region"
        aria-label={INSPECTOR_TABS.find((t) => t.id === tab)?.label}
        className="pr-inspector-body"
      >
        {tab === "map" && map}
        {tab === "preview" && preview}
        {tab === "checklist" && checklist}
        {tab === "crosspost" && crosspost}
        {tab === "relations" && relations}
        {tab === "info" && info}
        {tab === "links" && (
          <LinksPanel links={links} error={linksError} onOpen={onOpenEntry} onReveal={onReveal} />
        )}
      </div>
    </div>
  );
}
