import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { useBelow } from "./web/useBelow";

const Row = styled(View, {
  name: "RowButton",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  width: "100%",
  // Full width alone, but shrinks to make room for a sibling (a pin, a menu) in a flex row.
  flexShrink: 1,
  minWidth: 0,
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
    flush: { true: { paddingVertical: 0, paddingHorizontal: 0 } },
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
  /** A CSS grid template: each child is one column, lined up with other rows and a header. */
  columns?: string;
  /** The template at the md breakpoint and below; children past its count should hide themselves. */
  narrowColumns?: string;
  /** No padding of its own: for a row inside a card that pads. */
  flush?: boolean;
}

const Head = styled(View, {
  name: "RowHeader",
  alignItems: "center",
  gap: "2",
  paddingVertical: "1",
  paddingHorizontal: "3",
  color: "$faint",
});

/** Column labels above RowButtons that share its `columns`. */
export function RowHeader({
  children,
  columns,
  narrowColumns,
}: {
  children: ReactNode;
  columns: string;
  narrowColumns?: string;
}) {
  const narrow = useBelow("md");
  return (
    <Head
      aria-hidden
      style={{
        display: "grid",
        gridTemplateColumns: narrow && narrowColumns ? narrowColumns : columns,
        fontSize: 11,
        fontWeight: 600,
      }}
    >
      {children}
    </Head>
  );
}

/** A whole list row that is one button: any content, in a line or in shared grid columns. */
export function RowButton({
  children,
  onPress,
  selected,
  disabled,
  columns,
  narrowColumns,
  flush,
  ...rest
}: RowButtonProps) {
  const narrow = useBelow("md");
  const template = narrow && narrowColumns ? narrowColumns : columns;
  return (
    <Row
      selected={!!selected}
      flush={!!flush}
      disabled={disabled}
      style={template ? { display: "grid", gridTemplateColumns: template } : undefined}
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
