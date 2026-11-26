import { useId } from "react";
import { View } from "@tamagui/core";
import { Box, Label } from "./parts";

interface TextAreaProps {
  label: string;
  value: string;
  onChange(value: string): void;
  rows?: number;
  placeholder?: string;
  disabled?: boolean;
}

/** A labelled field for editable multiline text. */
export function TextArea({
  label,
  value,
  onChange,
  rows = 3,
  placeholder,
  disabled,
}: TextAreaProps) {
  const id = useId();
  return (
    <View gap="1" width="100%">
      <Label render={<label htmlFor={id} />}>{label}</Label>
      <Box
        height="auto"
        paddingVertical="2"
        disabled={disabled}
        style={{ resize: "vertical" }}
        render={
          <textarea
            id={id}
            rows={rows}
            value={value}
            placeholder={placeholder}
            disabled={disabled}
            onChange={(e) => onChange(e.target.value)}
          />
        }
      />
    </View>
  );
}
