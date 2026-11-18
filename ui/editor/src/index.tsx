import { useEffect, useState } from "react";
import type { Bridge } from "@pressroom/bridge";

export { MarkdownEditor } from "./editor/MarkdownEditor";
export type { MarkdownEditorProps } from "./editor/MarkdownEditor";
export { Preview } from "./preview/Preview";
export { ReferencePicker } from "./references/ReferencePicker";
export type { ReferencePickerProps } from "./references/ReferencePicker";
export { formatLink, formatQuote } from "./references/references";
export type { Reference, ReferenceSource } from "./references/references";
export { renderMarkdown } from "./preview/render";

export function VersionBadge({ bridge }: { bridge: Bridge }) {
  const [v, setV] = useState("…");
  useEffect(() => {
    bridge.version().then(setV);
  }, [bridge]);
  return <span>core {v}</span>;
}
