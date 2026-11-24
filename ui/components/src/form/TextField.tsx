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
  placeholder?: string;
  disabled?: boolean;
  type?: "text" | "url" | "email" | "password" | "search";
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
  placeholder,
  disabled,
  type = "text",
  input,
}: TextFieldProps) {
  const id = useId();
  const described = [help && `${id}-h`, error && `${id}-e`].filter(Boolean).join(" ");
  return (
    <View gap="1" width="100%">
      <Label render={<label htmlFor={id} />} style={hideLabel ? hidden : undefined}>
        {label}
      </Label>
      <Box
        invalid={!!error}
        disabled={disabled}
        render={
          <input
            {...input}
            id={id}
            type={type}
            value={value}
            placeholder={placeholder}
            disabled={disabled}
            aria-invalid={error ? true : undefined}
            aria-describedby={described || undefined}
            onChange={(e) => onChange(e.target.value)}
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
