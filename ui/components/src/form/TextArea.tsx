import {
  useId,
  useLayoutEffect,
  useRef,
  type ReactNode,
  type Ref,
  type TextareaHTMLAttributes,
} from "react";
import { View } from "@tamagui/core";
import { Box, Help, Label } from "./parts";

export interface TextAreaProps {
  label: string;
  value: string;
  onChange?(value: string): void;
  /** Visible rows (the minimum height when maxRows is set). Default 3. */
  rows?: number;
  /** Grow with the text up to this many rows, then scroll. Without it the box is `rows` tall and can be resized by hand. */
  maxRows?: number;
  /** Monospace and a little smaller: for Markdown, code or a preview of one. */
  mono?: boolean;
  /** Show the text without letting it be edited; it can still be selected and copied. */
  readOnly?: boolean;
  placeholder?: string;
  disabled?: boolean;
  /** Help under the box, on the left of the footer. */
  help?: string;
  /** The right of the footer, under the box, e.g. a character count. */
  footer?: ReactNode;
  /** Shown between the label and the box (a formatting toolbar, see MarkdownTextArea). */
  toolbar?: ReactNode;
  /** The element, for a screen or a toolbar that moves the caret or focus. */
  inputRef?: Ref<HTMLTextAreaElement>;
  /** Other native attributes (onKeyDown, onSelect, aria-*); they are merged, not replaced. */
  input?: Omit<
    TextareaHTMLAttributes<HTMLTextAreaElement>,
    "value" | "onChange" | "rows" | "readOnly" | "disabled" | "placeholder" | "id"
  >;
  /** Escape in the field (e.g. dismiss a note editor). Return false to leave it to an enclosing layer. */
  onEscape?(): boolean | void;
  /** Submit the field with Meta/Ctrl+Enter. Return false when another control owns the key. */
  onSubmit?(): boolean | void;
}

/** A labelled field for multiline text: grows with its text when maxRows is set, and has a footer for help and counts. */
export function TextArea({
  label,
  value,
  onChange,
  rows = 3,
  maxRows,
  mono,
  readOnly,
  placeholder,
  disabled,
  help,
  footer,
  toolbar,
  inputRef,
  input,
  onEscape,
  onSubmit,
}: TextAreaProps) {
  const id = useId();
  const own = useRef<HTMLTextAreaElement | null>(null);
  const setRef = (el: HTMLTextAreaElement | null) => {
    own.current = el;
    if (typeof inputRef === "function") inputRef(el);
    else if (inputRef) (inputRef as { current: HTMLTextAreaElement | null }).current = el;
  };

  // Auto-grow: fit the box to its text between `rows` and `maxRows`, then scroll. Runs before
  // paint, so the box never flashes at the wrong height. Measured from the computed style so it
  // follows the font and the padding without hard-coded numbers.
  useLayoutEffect(() => {
    const el = own.current;
    if (!el || !maxRows) return;
    el.style.height = "auto";
    const cs = getComputedStyle(el);
    const px = (v: string) => parseFloat(v) || 0;
    const lineHeight = px(cs.lineHeight) || px(cs.fontSize) * 1.45 || 20;
    // scrollHeight counts the padding but not the border; box-sizing is border-box.
    const border = px(cs.borderTopWidth) + px(cs.borderBottomWidth);
    const chrome = px(cs.paddingTop) + px(cs.paddingBottom) + border;
    const min = rows * lineHeight + chrome;
    const max = maxRows * lineHeight + chrome;
    const want = el.scrollHeight + border;
    el.style.height = `${Math.min(Math.max(want, min), max)}px`;
    el.style.overflowY = want > max ? "auto" : "hidden";
  }, [value, rows, maxRows]);

  const described = [help && `${id}-h`, input?.["aria-describedby"]].filter(Boolean).join(" ");
  return (
    <View gap="1" width="100%">
      <Label render={<label htmlFor={id} />}>{label}</Label>
      {toolbar}
      <Box
        height="auto"
        paddingVertical="2"
        disabled={disabled}
        {...(mono ? { fontFamily: "mono" } : {})}
        // lineHeight and fontSize go through `style` as px strings: as Tamagui props a bare number
        // is looked up as a token, which made the line height huge.
        style={{
          resize: maxRows ? "none" : "vertical",
          ...(mono ? { fontSize: "13px", lineHeight: "19px" } : {}),
        }}
        render={
          <textarea
            {...input}
            ref={setRef}
            id={id}
            rows={rows}
            value={value}
            placeholder={placeholder}
            disabled={disabled}
            readOnly={readOnly}
            aria-describedby={described || undefined}
            onChange={(e) => (onChange ? onChange(e.target.value) : "")}
            onKeyDown={(e) => {
              input?.onKeyDown?.(e);
              if (e.defaultPrevented || e.nativeEvent.isComposing) return;
              const action =
                e.key === "Escape"
                  ? onEscape
                  : e.key === "Enter" && (e.metaKey || e.ctrlKey)
                    ? onSubmit
                    : undefined;
              if (action && action() !== false) e.preventDefault();
            }}
          />
        }
      />
      {(help || footer) && (
        <View flexDirection="row" justifyContent="space-between" alignItems="baseline" gap="2">
          {help ? <Help id={`${id}-h`}>{help}</Help> : <View />}
          {footer}
        </View>
      )}
    </View>
  );
}
