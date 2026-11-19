export type EntryView = "list" | "cards";

export interface ViewToggleProps {
  value: EntryView;
  onChange(view: EntryView): void;
}

const VIEWS: Array<[EntryView, string]> = [["list", "List"], ["cards", "Cards"]];

/** Switches the entry list between rows and cards. */
export function ViewToggle({ value, onChange }: ViewToggleProps) {
  return (
    <div className="pr-tabs" role="group" aria-label="View">
      {VIEWS.map(([view, label]) => (
        <button key={view} type="button" aria-pressed={value === view} onClick={() => value !== view && onChange(view)}>{label}</button>
      ))}
    </div>
  );
}
