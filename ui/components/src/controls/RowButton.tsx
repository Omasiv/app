import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";

const Row = styled(View, {
  name: "RowButton",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  width: "100%",
  paddingVertical: "2",
  paddingHorizontal: "3",
  borderRadius: 8,
  borderWidth: 0,
  backgroundColor: { default: "transparent", hover: "$sunk" },
  color: "$text",
  textAlign: "left",
  cursor: "pointer",
  variants: {
    selected: { true: { backgroundColor: "$sunk" } },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
  } as const,
});

export interface RowButtonProps {
  children: ReactNode;
  onPress?(): void;
  /** The row now shown (marked aria-current). */
  selected?: boolean;
  disabled?: boolean;
  "aria-label"?: string;
  title?: string;
}

/** A whole list row that is one button: any content, laid out in a line. */
export function RowButton({ children, onPress, selected, disabled, ...rest }: RowButtonProps) {
  return (
    <Row
      selected={!!selected}
      disabled={disabled}
      render={
        <button
          type="button"
          aria-current={selected ? true : undefined}
          disabled={disabled}
          {...rest}
        />
      }
      onPress={disabled ? undefined : onPress}
    >
      {children}
    </Row>
  );
}
