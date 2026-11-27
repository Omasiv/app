import { Tabs } from "@pressroom/components";
import type { Screen } from "../shell/nav";

export type LibraryTab = "saved" | "notes" | "maps";

export function LibraryTabs({
  value,
  onChange,
}: {
  value: LibraryTab;
  onChange(tab: LibraryTab): void;
}) {
  return (
    <Tabs
      id="library-tabs"
      label="Library sections"
      navigation
      value={value}
      onChange={onChange}
      tabs={[
        { value: "saved", label: "Saved" },
        { value: "notes", label: "Notes" },
        { value: "maps", label: "Maps" },
      ]}
    />
  );
}

export function libraryTabScreen(tab: LibraryTab): Screen {
  if (tab === "notes") return { kind: "library-notes" };
  if (tab === "maps") return { kind: "library-maps" };
  return { kind: "library" };
}
