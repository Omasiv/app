import { useLayoutEffect, useRef, type KeyboardEvent, type ReactNode } from "react";
import { View } from "@tamagui/core";
import { IconButton } from "../controls/IconButton";
import { TextArea, type TextAreaProps } from "./TextArea";
import {
  applyAction,
  continueList,
  shortcutAction,
  type FormatAction,
  type FormatResult,
} from "./markdownFormat";

export type MarkdownTextAreaProps = Omit<TextAreaProps, "toolbar" | "inputRef">;

const isMac =
  typeof navigator !== "undefined" && /Mac|iPhone|iPad|iPod/.test(navigator.platform ?? "");
const mod = (key: string) => (isMac ? `⌘${key}` : `Ctrl+${key}`);

const TOOLS: { action: FormatAction; label: string; shortcut?: string; icon: string }[] = [
  {
    action: "bold",
    label: "Bold",
    shortcut: "B",
    icon: "M5 3h4.5a2.5 2.5 0 0 1 0 5H5zM5 8h5a2.5 2.5 0 0 1 0 5H5z",
  },
  { action: "italic", label: "Italic", shortcut: "I", icon: "M10 3H6M10 13H6M9 3 7 13" },
  { action: "code", label: "Code", icon: "M5.5 5 2.5 8l3 3M10.5 5l3 3-3 3M9 3 7 13" },
  {
    action: "link",
    label: "Link",
    shortcut: "K",
    icon: "M7 5.5 8.5 4a2.1 2.1 0 0 1 3 3L10 8.5M9 10.5 7.5 12a2.1 2.1 0 0 1-3-3L6 7.5M6.5 9.5l3-3",
  },
  { action: "heading", label: "Heading", icon: "M3 3v10M13 3v10M3 8h10" },
  {
    action: "list",
    label: "Bulleted list",
    icon: "M6 4h7M6 8h7M6 12h7M3 4h.01M3 8h.01M3 12h.01",
  },
  { action: "quote", label: "Quote", icon: "M3 4v8M6 5.5h7M6 8h7M6 10.5h4" },
];

/**
 * A TextArea for Markdown: a formatting toolbar above the box, Cmd/Ctrl+B, +I and +K on the field,
 * and Enter continues a bulleted list. Only for text that is really Markdown (or HTML): a
 * plain-text destination (Mastodon, Micropub, Bluesky) gets a plain TextArea.
 */
export function MarkdownTextArea({
  value,
  onChange,
  disabled,
  readOnly,
  input,
  ...rest
}: MarkdownTextAreaProps) {
  const ref = useRef<HTMLTextAreaElement | null>(null);
  // A selection to put back once the new value is rendered (the caret would jump to the end).
  const pending = useRef<{ start: number; end: number } | null>(null);
  useLayoutEffect(() => {
    const p = pending.current;
    const el = ref.current;
    if (!p || !el) return;
    pending.current = null;
    el.setSelectionRange(p.start, p.end);
  }, [value]);

  const apply = (r: FormatResult) => {
    const el = ref.current;
    if (r.value === value) {
      el?.setSelectionRange(r.selectionStart, r.selectionEnd);
    } else {
      pending.current = { start: r.selectionStart, end: r.selectionEnd };
      if (onChange) onChange(r.value);
    }
  };

  const run = (action: FormatAction) => {
    const el = ref.current;
    if (!el || disabled || readOnly) return;
    el.focus();
    apply(applyAction(action, el.value, el.selectionStart, el.selectionEnd));
  };

  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    input?.onKeyDown?.(e);
    if (e.defaultPrevented || readOnly) return;
    const el = e.currentTarget;
    if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey) {
      const action = shortcutAction(e.key);
      if (action) {
        // Handled here, so the app's own $mod+k (the palette) does not also open.
        e.preventDefault();
        e.stopPropagation();
        apply(applyAction(action, el.value, el.selectionStart, el.selectionEnd));
      }
      return;
    }
    if (
      e.key === "Enter" &&
      !e.shiftKey &&
      !e.altKey &&
      !e.metaKey &&
      !e.ctrlKey &&
      !e.nativeEvent.isComposing
    ) {
      const r = continueList(el.value, el.selectionStart, el.selectionEnd);
      if (r) {
        e.preventDefault();
        apply(r);
      }
    }
  };

  const toolbar: ReactNode = (
    <View role="toolbar" aria-label="Formatting" flexDirection="row" alignItems="center" gap="1">
      {TOOLS.map((t) => (
        <IconButton
          key={t.action}
          label={t.label}
          title={t.shortcut ? `${t.label} (${mod(t.shortcut)})` : t.label}
          disabled={disabled || readOnly}
          onPress={() => run(t.action)}
        >
          <svg
            aria-hidden="true"
            viewBox="0 0 16 16"
            width={16}
            height={16}
            fill="none"
            stroke="currentColor"
            strokeWidth={1.6}
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d={t.icon} />
          </svg>
        </IconButton>
      ))}
    </View>
  );

  return (
    <TextArea
      {...rest}
      value={value}
      onChange={onChange}
      disabled={disabled}
      readOnly={readOnly}
      toolbar={toolbar}
      inputRef={ref}
      input={{ ...input, onKeyDown }}
    />
  );
}
