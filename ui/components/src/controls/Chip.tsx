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
  children?: ReactNode;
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
  /** A choice from a list: when on, it is filled and carries a check mark, not only a border. */
  check?: boolean;
  /** Renders a preset colour and exposes the chip as a radio choice. */
  swatch?: string;
  role?: "button" | "radio";
  checked?: boolean;
  "aria-label"?: string;
  type?: "button";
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
  check,
  swatch,
  role,
  checked,
  "aria-label": ariaLabel,
  type = "button",
}: ChipProps) {
  const filled = !!check && !!pressed;
  return (
    <Shell
      on={!!(pressed ?? checked)}
      style={{
        ...(filled ? { background: "color-mix(in srgb, var(--accent) 18%, transparent)" } : {}),
        ...(role === "radio"
          ? { width: 32, height: 32, minWidth: 32, padding: 0, borderRadius: 8 }
          : {}),
        ...(swatch
          ? { width: 34, height: 34, minWidth: 34, padding: 0, borderRadius: 9, background: swatch }
          : {}),
      }}
      tone={tone}
      disabled={disabled}
      render={
        <button
          type={type}
          aria-pressed={role === "radio" ? undefined : pressed}
          aria-expanded={expanded}
          disabled={disabled}
          title={title}
          role={role}
          aria-checked={role === "radio" ? checked : undefined}
          aria-label={ariaLabel}
        />
      }
      onPress={disabled ? undefined : onPress}
    >
      {filled && (
        <svg
          viewBox="0 0 16 16"
          width="12"
          height="12"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          data-chip-check=""
        >
          <path d="m3.5 8.5 3 3 6-7" />
        </svg>
      )}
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
