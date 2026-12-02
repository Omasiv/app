import { Segmented } from "@omasiv/components";
import { TOOLS, type ToolId } from "./tools";

/**
 * The floating tool bar. Choosing a tool opens its card; choosing the open tool closes it. Nothing
 * is open when `value` is null.
 */
export function EditorToolbar({
  value,
  onChange,
}: {
  value: ToolId | null;
  onChange(tool: ToolId | null): void;
}) {
  return (
    <div className="ie-toolbar">
      <Segmented<ToolId | "">
        label="Tools"
        compact
        value={value ?? ""}
        onChange={(next) => onChange(next === "" || next === value ? null : next)}
        options={TOOLS.map((t) => ({ value: t.id, label: t.label }))}
      />
    </div>
  );
}
