import { useId, type ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Help, Label } from "./parts";

const Option = styled(View, {
  name: "SegmentedOption",
  flexDirection: "row",
  alignItems: "flex-start",
  gap: "2",
  padding: "2",
  borderRadius: 8,
  borderWidth: 1,
  borderColor: "$hair",
  cursor: "pointer",
  variants: { on: { true: { borderColor: "$accent", backgroundColor: "$sunk" } } } as const,
});

export interface SegmentedOption<T extends string> {
  value: T;
  label: string;
  description?: ReactNode;
}

export interface SegmentedProps<T extends string> {
  /** Names the group (read by screen readers). */
  label: string;
  value: T;
  onChange(value: T): void;
  options: SegmentedOption<T>[];
  disabled?: boolean;
}

/** One choice of a few, as a radio group of cards. */
export function Segmented<T extends string>({
  label,
  value,
  onChange,
  options,
  disabled,
}: SegmentedProps<T>) {
  const name = useId();
  return (
    <View role="radiogroup" aria-label={label} gap={6}>
      {options.map((o) => (
        <Option key={o.value} on={o.value === value} render={<label />}>
          <input
            type="radio"
            name={name}
            value={o.value}
            checked={o.value === value}
            disabled={disabled}
            aria-label={o.label}
            onChange={() => onChange(o.value)}
          />
          <View gap={2} flexShrink={1}>
            <Label>{o.label}</Label>
            {o.description && <Help>{o.description}</Help>}
          </View>
        </Option>
      ))}
    </View>
  );
}
