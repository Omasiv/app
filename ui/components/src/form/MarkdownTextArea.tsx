import { useLayoutEffect, useRef, type KeyboardEvent, type ReactNode } from "react";
import { View } from "@tamagui/core";
import { Bold, Code, Heading1, Italic, Link, List, Quote, type LucideIcon } from "lucide-react";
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

const TOOLS: { action: FormatAction; label: string; shortcut?: string; icon: LucideIcon }[] = [
  { action: "bold", label: "Bold", shortcut: "B", icon: Bold },
  { action: "italic", label: "Italic", shortcut: "I", icon: Italic },
  { action: "code", label: "Code", icon: Code },
  { action: "link", label: "Link", shortcut: "K", icon: Link },
  { action: "heading", label: "Heading", icon: Heading1 },
  { action: "list", label: "Bulleted list", icon: List },
  { action: "quote", label: "Quote", icon: Quote },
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
          <t.icon size={16} strokeWidth={1.6} aria-hidden="true" />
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
