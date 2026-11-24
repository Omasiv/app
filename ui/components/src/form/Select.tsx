import { useId } from "react";
import { View } from "@tamagui/core";
import { Box, Label, hidden } from "./parts";

export interface SelectOption {
  value: string;
  label: string;
}

export interface SelectProps {
  label: string;
  value: string;
  onChange(value: string): void;
  options: SelectOption[];
  hideLabel?: boolean;
  disabled?: boolean;
}

/** A labelled native select. */
export function Select({ label, value, onChange, options, hideLabel, disabled }: SelectProps) {
  const id = useId();
  return (
    <View gap="1">
      <Label render={<label htmlFor={id} />} style={hideLabel ? hidden : undefined}>
        {label}
      </Label>
      <Box
        disabled={disabled}
        width="auto"
        render={
          <select
            id={id}
            value={value}
            disabled={disabled}
            onChange={(e) => onChange(e.target.value)}
          />
        }
      >
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </Box>
    </View>
  );
}
