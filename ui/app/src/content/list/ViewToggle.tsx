import { GridIcon, ListIcon, Segmented } from "@omasiv/components";
export type EntryView = "list" | "cards";

export interface ViewToggleProps {
  value: EntryView;
  onChange(view: EntryView): void;
}

/** Switches the entry list between cards (grid) and list (rows), matching the Home layout toggle. */
export function ViewToggle({ value, onChange }: ViewToggleProps) {
  return (
    <Segmented<EntryView>
      compact
      tall
      label="View"
      value={value}
      onChange={(v) => v !== value && onChange(v)}
      options={[
        { value: "cards", label: "Cards", iconOnly: true, icon: <GridIcon size={14} /> },
        { value: "list", label: "List", iconOnly: true, icon: <ListIcon size={14} /> },
      ]}
    />
  );
}
