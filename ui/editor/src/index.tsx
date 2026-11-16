import { useEffect, useState } from "react";
import type { Bridge } from "@pressroom/bridge";

export { MarkdownEditor } from "./MarkdownEditor";
export type { MarkdownEditorProps } from "./MarkdownEditor";
export { Preview } from "./Preview";
export { renderMarkdown } from "./render";

export function VersionBadge({ bridge }: { bridge: Bridge }) {
  const [v, setV] = useState("…");
  useEffect(() => {
    bridge.version().then(setV);
  }, [bridge]);
  return <span>core {v}</span>;
}
