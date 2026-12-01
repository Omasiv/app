import { useId, type InputHTMLAttributes } from "react";
import { View } from "@tamagui/core";
import { Box, ErrorText, Help, Label, hidden } from "./parts";

export interface TextFieldProps {
  label: string;
  value: string;
  onChange(value: string): void;
  /** Keep the label for screen readers only (e.g. in a settings row that already names it). */
  hideLabel?: boolean;
  help?: string;
  /** Shown as an alert under the field; the field is marked invalid. */
  error?: string;
  /** The value differs from what was loaded: the edge takes the accent colour. */
  changed?: boolean;
  placeholder?: string;
  disabled?: boolean;
  /** Compact control for filter bars and dense inspector rows. */
  size?: "default" | "small";
  type?: "text" | "url" | "email" | "password" | "search" | "number" | "date" | "datetime-local";
  /** Enter in the field (submit, or confirm a rename). */
  /** Return false when an enclosing form or another control owns the key. */
  onEnter?(): boolean | void;
  /** Escape in the field (e.g. revert a rename). */
  /** Return false when Escape belongs to a containing layer. */
  onEscape?(): boolean | void;
  /** Other native input attributes (onBlur, onKeyDown, autoFocus, spellCheck, inputMode…). */
  input?: Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange" | "type">;
}

/** A labelled one-line text input with help and an error. */
export function TextField({
  label,
  value,
  onChange,
  hideLabel,
  help,
  error,
  changed,
  placeholder,
  disabled,
  size = "default",
  type = "text",
  onEnter,
  onEscape,
  input,
}: TextFieldProps) {
  const id = useId();
  // The caller may name its own description or mark the field invalid (an error shown elsewhere):
  // both are merged with the ones this field gives, not replaced.
  const described =
    [help && `${id}-h`, error && `${id}-e`, input?.["aria-describedby"]]
      .filter(Boolean)
      .join(" ") || undefined;
  const invalid = !!error || !!input?.["aria-invalid"];
  return (
    <View gap="2" width="100%">
      <Label
        render={<label htmlFor={id} />}
        paddingHorizontal={0}
        style={hideLabel ? hidden : undefined}
      >
        {label}
      </Label>
      <Box
        invalid={invalid}
        changed={!!changed && !invalid}
        disabled={disabled}
        size={size === "small" ? "small" : undefined}
        data-field-size={size}
        render={
          <input
            {...input}
            id={id}
            type={type}
            value={value}
            placeholder={placeholder}
            disabled={disabled}
            aria-invalid={invalid ? true : undefined}
            aria-describedby={described}
            onChange={(e) => onChange(e.target.value)}
            onKeyDown={(e) => {
              input?.onKeyDown?.(e);
              if (e.defaultPrevented || e.nativeEvent.isComposing) return;
              const action =
                e.key === "Enter" ? onEnter : e.key === "Escape" ? onEscape : undefined;
              if (action && action() !== false) e.preventDefault();
            }}
          />
        }
      />
      {help && <Help id={`${id}-h`}>{help}</Help>}
      {error && (
        <ErrorText id={`${id}-e`} role="alert">
          {error}
        </ErrorText>
      )}
    </View>
  );
}
