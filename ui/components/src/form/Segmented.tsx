import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Help, Label } from "./parts";

const Card = styled(View, {
  name: "SegmentedOption",
  flexDirection: "column",
  alignItems: "flex-start",
  gap: 2,
  padding: "2",
  borderRadius: 8,
  borderWidth: 1,
  borderColor: "$hair",
  backgroundColor: "transparent",
  cursor: "pointer",
  variants: { on: { true: { borderColor: "$accent", backgroundColor: "$sunk" } } } as const,
});

const Track = styled(View, {
  name: "SegmentedTrack",
  flexDirection: "row",
  alignSelf: "flex-start",
  padding: 2,
  gap: 2,
  borderRadius: "round",
  backgroundColor: "$sunk",
});

const Pill = styled(View, {
  name: "SegmentedPill",
  height: 24,
  paddingHorizontal: "2.5",
  borderRadius: "round",
  borderWidth: 0,
  alignItems: "center",
  justifyContent: "center",
  backgroundColor: "transparent",
  cursor: "pointer",
  variants: { on: { true: { backgroundColor: "$panel", boxShadow: "var(--shadow)" } } } as const,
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
  /** A row of small pills instead of cards (no descriptions). */
  compact?: boolean;
  disabled?: boolean;
}

/** One choice of a few: a radio group of cards, or of pills when compact. */
export function Segmented<T extends string>({
  label,
  value,
  onChange,
  options,
  compact,
  disabled,
}: SegmentedProps<T>) {
  const Group = compact ? Track : View;
  return (
    <Group role="radiogroup" aria-label={label} gap={compact ? 2 : 6}>
      {options.map((o) => {
        const on = o.value === value;
        const button = (
          <button
            type="button"
            role="radio"
            aria-checked={on}
            aria-label={o.label}
            disabled={disabled}
          />
        );
        const press = disabled ? undefined : () => onChange(o.value);
        return compact ? (
          <Pill key={o.value} on={on} render={button} onPress={press}>
            <Text
              fontFamily="body"
              fontSize="label"
              fontWeight="500"
              color={on ? "$text" : "$muted"}
            >
              {o.label}
            </Text>
          </Pill>
        ) : (
          <Card key={o.value} on={on} render={button} onPress={press}>
            <Label>{o.label}</Label>
            {o.description && <Help>{o.description}</Help>}
          </Card>
        );
      })}
    </Group>
  );
}
