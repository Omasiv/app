import { useId, type InputHTMLAttributes } from "react";
import { View } from "@tamagui/core";
import { Box, Label, hidden } from "./parts";

const HEX = /^#[0-9a-f]{6}$/i;

/** A native colour chooser paired with an editable hex value. Invalid intermediate hex stays editable. */
export function ColorField({
  label,
  value,
  onChange,
  input,
}: {
  label: string;
  value: string;
  onChange(value: string): void;
  input?: Omit<InputHTMLAttributes<HTMLInputElement>, "type" | "value" | "onChange">;
}) {
  const id = useId();
  return (
    <View flexDirection="row" alignItems="center" gap={1.5} minWidth={0}>
      <Label render={<label htmlFor={`${id}-hex`} />} style={hidden}>
        {label}
      </Label>
      <Box
        width={30}
        height={26}
        paddingHorizontal={0}
        overflow="hidden"
        render={
          <input
            type="color"
            aria-label={label}
            value={HEX.test(value) ? value : "#000000"}
            onChange={(e) => onChange(e.target.value)}
          />
        }
      />
      <Box
        flex={1}
        minWidth={0}
        height={26}
        paddingHorizontal={8}
        render={
          <input
            {...input}
            id={`${id}-hex`}
            aria-label={`${label}, hex`}
            value={value}
            spellCheck={false}
            onChange={(e) => onChange(e.target.value)}
          />
        }
      />
    </View>
  );
}
