/** The image editor's tools, in the order the tool bar shows them. */
export type ToolId = "crop" | "size" | "frame" | "background" | "output";

export const TOOLS: { id: ToolId; label: string }[] = [
  { id: "crop", label: "Crop" },
  { id: "size", label: "Size" },
  { id: "frame", label: "Frame" },
  { id: "background", label: "Background" },
  { id: "output", label: "Output" },
];

export function toolLabel(id: ToolId): string {
  return TOOLS.find((t) => t.id === id)?.label ?? id;
}
