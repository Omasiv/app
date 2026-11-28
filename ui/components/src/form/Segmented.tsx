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
  width: "max-content",
  padding: 2,
  gap: 2,
  borderRadius: "round",
  backgroundColor: "$sunk",
  variants: { fill: { true: { width: "100%", alignSelf: "stretch" } } } as const,
});

/** The height of the options when the group is pill height (see `tall`). */
const TALL = 30;

const Pill = styled(View, {
  name: "SegmentedPill",
  // Icon, label and count on one line.
  flexDirection: "row",
  gap: 4,
  whiteSpace: "nowrap",
  // 2 + 26 + 2 = 30: the track is as tall as a Button, so the two sit level in a row.
  height: 26,
  paddingHorizontal: "2.5",
  borderRadius: "round",
  borderWidth: 0,
  alignItems: "center",
  justifyContent: "center",
  backgroundColor: "transparent",
  cursor: "pointer",
  variants: {
    on: { true: { backgroundColor: "$panel" } },
    fill: { true: { flexGrow: 1, flexBasis: 0 } },
    tall: { true: { height: TALL } },
  } as const,
});

export interface SegmentedOption<T extends string> {
  value: T;
  label: string;
  description?: ReactNode;
  /** Shown before the label (compact only). */
  icon?: ReactNode;
  /** Show only the icon (compact only); the label still names it and shows on hover. */
  iconOnly?: boolean;
  /** Shown after the label, muted, like a count (compact only; not part of the name). */
  suffix?: ReactNode;
  /** This one can't be chosen now; say why in `title`. */
  disabled?: boolean;
  title?: string;
}

export interface SegmentedProps<T extends string> {
  /** Names the group (read by screen readers). */
  label: string;
  value: T;
  // T comes from `value` and `options`, so a state setter fits `onChange` without widening to string.
  onChange(value: NoInfer<T>): void;
  options: SegmentedOption<T>[];
  /** A row of small pills instead of cards (no descriptions). */
  compact?: boolean;
  /** Compact only: span the whole row, each option an equal share. */
  fill?: boolean;
  /** Compact only: as tall as a SearchPill or pill Select (34px), to sit level with them. */
  tall?: boolean;
  disabled?: boolean;
}

/** One choice of a few: a radio group of cards, or of pills when compact. */
export function Segmented<T extends string>({
  label,
  value,
  onChange,
  options,
  compact,
  fill,
  tall,
  disabled,
}: SegmentedProps<T>) {
  // Arrow keys move the choice to the next usable option, wrapping, as a radio group does.
  const move = (from: T, dir: 1 | -1, group: HTMLElement | null) => {
    const usable = options.filter((o) => !o.disabled);
    const at = usable.findIndex((o) => o.value === from);
    const next = usable[(at + dir + usable.length) % usable.length];
    if (!next) return;
    onChange(next.value);
    group?.querySelector<HTMLElement>(`[data-value="${CSS.escape(next.value)}"]`)?.focus();
  };
  const items = options.map((o) => {
    const on = o.value === value;
    const off = disabled || o.disabled;
    const button = (
      <button
        type="button"
        role="radio"
        aria-checked={on}
        aria-label={o.label}
        disabled={off}
        title={o.title ?? (o.iconOnly ? o.label : undefined)}
        data-value={o.value}
        tabIndex={on ? 0 : -1}
        onKeyDown={(e) => {
          if (disabled) return;
          const dir =
            e.key === "ArrowRight" || e.key === "ArrowDown"
              ? 1
              : e.key === "ArrowLeft" || e.key === "ArrowUp"
                ? -1
                : 0;
          if (!dir) return;
          e.preventDefault();
          move(o.value, dir, e.currentTarget.parentElement);
        }}
      />
    );
    const press = off ? undefined : () => onChange(o.value);
    return compact ? (
      <Pill key={o.value} on={on} fill={!!fill} tall={!!tall} render={button} onPress={press}>
        {o.icon && (
          <View alignItems="center" justifyContent="center" color={on ? "$text" : "$muted"}>
            {o.icon}
          </View>
        )}
        {!o.iconOnly && (
          <Text fontFamily="body" fontSize="label" fontWeight="500" color={on ? "$text" : "$muted"}>
            {o.label}
          </Text>
        )}
        {o.suffix !== undefined && (
          <Text fontFamily="body" fontSize="label" color="$muted" marginLeft="1">
            {o.suffix}
          </Text>
        )}
      </Pill>
    ) : (
      <Card key={o.value} on={on} render={button} onPress={press}>
        <Label>{o.label}</Label>
        {o.description && <Help>{o.description}</Help>}
      </Card>
    );
  });
  return compact ? (
    <Track role="radiogroup" aria-label={label} gap={2} fill={!!fill}>
      {items}
    </Track>
  ) : (
    <View role="radiogroup" aria-label={label} gap={6}>
      {items}
    </View>
  );
}
