import { useEffect, useState } from "react";
import type { Bridge } from "@omasiv/bridge";

export { MarkdownEditor, ENTRY_PLACEHOLDER } from "./editor/MarkdownEditor";
export type { MarkdownEditorProps, EditorCommand } from "./editor/MarkdownEditor";
export type { EditorPrefs, FontFamily, LineNumbers } from "./editor/editorPrefs";
export {
  EDITOR_PREF_DEFAULTS,
  FAMILY_OPTIONS,
  LINE_NUMBER_OPTIONS,
  SIZE_OPTIONS,
} from "./editor/editorPrefs";
export type { ImageChoice, MediaPickerApi } from "./editor/images";
export { Preview } from "./preview/Preview";
export { CodeBlock } from "./code/CodeBlock";
export { ReferencePicker } from "./references/ReferencePicker";
export type { ReferencePickerProps } from "./references/ReferencePicker";
export { formatLink, formatQuote } from "./references/references";
export type { Reference, ReferenceSource } from "./references/references";
export { renderMarkdown } from "./preview/render";
export { LivePreview } from "./livepreview/LivePreview";
export type { LivePreviewProps } from "./livepreview/LivePreview";
export { PreviewFrame } from "./livepreview/PreviewFrame";
export { PreviewLimits } from "./livepreview/PreviewLimits";
export { PreviewMissing } from "./livepreview/PreviewMissing";
export { outline } from "./outline/outline";
export type { OutlineItem } from "./outline/outline";
export { OutlinePanel } from "./outline/OutlinePanel";
export type { OutlinePanelProps } from "./outline/OutlinePanel";
export { OutlineRail } from "./outline/OutlineRail";
export type { OutlineRailProps } from "./outline/OutlineRail";
export { readingStats, WORDS_PER_MINUTE } from "./status/stats";
export type { ReadingStats } from "./status/stats";
export { StatusLine } from "./status/StatusLine";
export type { StatusLineProps } from "./status/StatusLine";

export function VersionBadge({ bridge }: { bridge: Bridge }) {
  const [v, setV] = useState("…");
  useEffect(() => {
    bridge.version().then(setV);
  }, [bridge]);
  return <span>core {v}</span>;
}
