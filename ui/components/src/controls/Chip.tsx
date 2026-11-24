import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";

const Shell = styled(View, {
  name: "Chip",
  flexDirection: "row",
  alignItems: "center",
  gap: "1",
  height: 26,
  paddingHorizontal: "2.5",
  borderRadius: "round",
  borderWidth: 1,
  borderColor: "$hair",
  backgroundColor: { default: "transparent", hover: "$sunk" },
  cursor: "pointer",
  variants: {
    on: { true: { borderColor: "$accent", backgroundColor: "$sunk" } },
    tone: {
      plain: {},
      danger: { borderColor: "$red", backgroundColor: "$redBg" },
      warn: { borderColor: "$amber", backgroundColor: "$amberBg" },
    },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
  } as const,
});

export interface ChipProps {
  /** The label; also the accessible name. */
  children: ReactNode;
  onPress?(): void;
  /** A filter toggle: whether it is on. */
  pressed?: boolean;
  /** Opens a menu or panel instead: whether it is open. */
  expanded?: boolean;
  /** A count shown muted after the label, not read as part of the name. */
  count?: ReactNode;
  /** Colours a chip that filters for a problem. */
  tone?: "plain" | "danger" | "warn";
  disabled?: boolean;
  title?: string;
}

/** A small rounded filter or add-filter button. */
export function Chip({
  children,
  onPress,
  pressed,
  expanded,
  count,
  tone = "plain",
  disabled,
  title,
}: ChipProps) {
  return (
    <Shell
      on={!!pressed}
      tone={tone}
      disabled={disabled}
      render={
        <button
          type="button"
          aria-pressed={pressed}
          aria-expanded={expanded}
          disabled={disabled}
          title={title}
        />
      }
      onPress={disabled ? undefined : onPress}
    >
      <Text fontFamily="body" fontSize="label" fontWeight="500" color="$text">
        {children}
      </Text>
      {count !== undefined && (
        <Text fontFamily="body" fontSize="label" color="$muted" aria-hidden>
          {count}
        </Text>
      )}
    </Shell>
  );
}
