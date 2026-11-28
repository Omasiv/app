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
    // After `selected`, so it wins: the open item in a list read top to bottom.
    strong: { true: { backgroundColor: "$accent", color: "$accentInk" } },
    checked: {
      true: { backgroundColor: "$accentWeak", boxShadow: "inset 0 0 0 1.5px var(--accent)" },
    },
    top: { true: { alignItems: "flex-start" } },
    flush: { true: { paddingVertical: 0, paddingHorizontal: 0 } },
    // No hover wash: the row around it reacts to the pointer, not the button.
    quiet: { true: { backgroundColor: { default: "transparent", hover: "transparent" } } },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
  } as const,
});

export interface RowButtonProps {
  children: ReactNode;
  onPress?(): void;
  /** The row now shown (marked aria-current). */
  selected?: boolean;
  /** How a selected row shows: a light tint, or filled with the accent (text follows). */
  emphasis?: "subtle" | "strong";
  /** Set while choosing several: the row is a checkbox in that state, not a link. */
  checked?: boolean;
  /** Line contents up at the top (for wrapping titles) rather than the middle. */
  align?: "center" | "top";
  disabled?: boolean;
  "aria-label"?: string;
  title?: string;
  /** A CSS grid template: each child is one column, lined up with other rows and a header. */
  columns?: string;
  /** The template at the md breakpoint and below; children past its count should hide themselves. */
  narrowColumns?: string;
  /** Overrides the window-width test for `narrowColumns`, for a list in a pane narrower than the window. */
  narrow?: boolean;
  /** No padding of its own: for a row inside a card that pads. */
  flush?: boolean;
  /** No hover wash, for a button inside a row that reacts to the pointer as a whole. */
  quiet?: boolean;
  /** Something the row opens is loading (aria-busy). */
  busy?: boolean;
  /** The row opens or folds something: whether it is open (aria-expanded). */
  expanded?: boolean;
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
  narrow: narrowNow,
}: {
  children: ReactNode;
  columns: string;
  narrowColumns?: string;
  /** Overrides the window-width test, for a list in a pane narrower than the window. */
  narrow?: boolean;
}) {
  const below = useBelow("md");
  const narrow = narrowNow ?? below;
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
  narrow: narrowNow,
  flush,
  emphasis = "subtle",
  checked,
  align = "center",
  busy,
  expanded,
  quiet,
  ...rest
}: RowButtonProps) {
  const below = useBelow("md");
  const narrow = narrowNow ?? below;
  const template = narrow && narrowColumns ? narrowColumns : columns;
  const choosing = checked !== undefined;
  const current = !!selected && !choosing;
  return (
    <Row
      selected={current}
      strong={current && emphasis === "strong"}
      checked={!!checked}
      top={align === "top"}
      flush={!!flush}
      quiet={!!quiet}
      disabled={disabled}
      style={template ? { display: "grid", gridTemplateColumns: template } : undefined}
      render={
        <button
          type="button"
          role={choosing ? "checkbox" : undefined}
          aria-checked={choosing ? !!checked : undefined}
          aria-current={current ? true : undefined}
          aria-busy={busy}
          aria-expanded={expanded}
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
