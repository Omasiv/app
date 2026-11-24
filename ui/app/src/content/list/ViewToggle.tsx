import { IconButton } from "@pressroom/components";
export type EntryView = "list" | "cards";

export interface ViewToggleProps {
  value: EntryView;
  onChange(view: EntryView): void;
}

const ICONS: Record<EntryView, string> = {
  list: "M8 6h13M8 12h13M8 18h13M3 6h1M3 12h1M3 18h1",
  cards: "M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z",
};
const VIEWS: Array<[EntryView, string]> = [
  ["list", "List"],
  ["cards", "Cards"],
];

/** Switches the entry list between rows and cards: two icon buttons. */
export function ViewToggle({ value, onChange }: ViewToggleProps) {
  return (
    <div className="pr-view-icons" role="group" aria-label="View">
      {VIEWS.map(([view, label]) => (
        <IconButton
          key={view}
          label={label}
          title={`${label} view`}
          pressed={value === view}
          onPress={() => value !== view && onChange(view)}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d={ICONS[view]} />
          </svg>
        </IconButton>
      ))}
    </div>
  );
}
