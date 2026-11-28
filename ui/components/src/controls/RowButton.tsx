import type { MouseEvent, ReactNode, Ref } from "react";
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
    alignTop: { true: { alignItems: "flex-start" } },
    flush: { true: { paddingVertical: 0, paddingHorizontal: 0 } },
    // No hover wash: the row around it reacts to the pointer, not the button.
    quiet: { true: { backgroundColor: { default: "transparent", hover: "transparent" } } },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
    vertical: { true: { flexDirection: "column", alignItems: "stretch", gap: "2" } },
    tone: {
      plain: {},
      ok: { color: "$green" },
      warn: { color: "$amber" },
      bad: { color: "$red" },
    },
    active: { true: { backgroundColor: "$sunk" } },
    visual: {
      row: {},
      outline: { paddingVertical: "1", paddingHorizontal: "2", borderRadius: 4 },
      card: {
        flexDirection: "column",
        alignItems: "stretch",
        gap: "2",
        padding: "3",
        borderWidth: 1,
        borderColor: "$line",
        borderRadius: 12,
        backgroundColor: "$panel",
      },
      tile: {
        flexDirection: "column",
        alignItems: "stretch",
        gap: "2",
        padding: "2",
        borderRadius: 10,
        backgroundColor: "$panel",
      },
      explore: {
        flexDirection: "column",
        alignItems: "stretch",
        gap: "1",
        paddingVertical: "2.5",
        paddingHorizontal: "3",
        borderRadius: 10,
      },
      suggestion: {
        flexDirection: "column",
        alignItems: "stretch",
        gap: "1",
        paddingVertical: "2",
        paddingHorizontal: "3",
        borderWidth: 1,
        borderColor: "$line",
        borderRadius: 10,
        backgroundColor: "$panel",
      },
      reference: {
        display: "grid",
        gridTemplateColumns: "minmax(0, 1fr)",
        width: "100%",
        gap: "1",
        paddingVertical: "2",
        paddingHorizontal: "2",
        borderRadius: 7,
        textAlign: "left",
      },
      libraryRow: {
        flexDirection: "column",
        alignItems: "stretch",
        gap: "1",
        paddingVertical: "2.5",
        paddingHorizontal: "3",
      },
      playerInfo: {
        flexDirection: "column",
        alignItems: "stretch",
        flex: 1,
        width: "auto",
        minWidth: 0,
        gap: 4,
        padding: 0,
        marginRight: 6,
      },
      quote: {
        flexDirection: "column",
        alignItems: "stretch",
        width: "100%",
        gap: 6,
        paddingVertical: "2.5",
        paddingHorizontal: "3",
        borderWidth: 1,
        borderLeftWidth: 3,
        borderColor: "$line",
        borderRadius: 10,
        backgroundColor: "transparent",
      },
      onboarding: {
        flexDirection: "column",
        alignItems: "flex-start",
        width: "100%",
        gap: 4,
        marginTop: 14,
        paddingVertical: "3",
        paddingHorizontal: 0,
        borderTopWidth: 1,
        borderTopColor: "$hair",
        borderRadius: 0,
      },
      healthTile: {
        flexDirection: "column",
        alignItems: "flex-start",
        gap: 4,
        paddingVertical: "3",
        paddingHorizontal: 14,
        borderWidth: 0,
        borderBottomWidth: 1,
        borderColor: "$hair",
        borderRadius: 0,
        backgroundColor: "transparent",
      },
      mediaRow: {
        display: "grid",
        gridTemplateColumns: "44px minmax(0, 2.4fr) 0.8fr 0.7fr 1fr 0.7fr",
        gap: 10,
        width: "100%",
        paddingLeft: 38,
      },
      listRow: {
        minHeight: 40,
        gap: 10,
        paddingVertical: "2",
        paddingHorizontal: "2",
      },
      exploreList: {
        flexDirection: "column",
        alignItems: "stretch",
        gap: "1",
        paddingVertical: "2.5",
        paddingHorizontal: "2.5",
        borderRadius: 8,
      },
      mapSearch: {
        minHeight: 28,
        paddingVertical: "1",
        paddingHorizontal: "2",
      },
      rail: {
        minHeight: 9,
        paddingVertical: 0,
        paddingHorizontal: 0,
        width: "auto",
        flexShrink: 0,
        color: "$muted",
        backgroundColor: "transparent",
        fontSize: 12,
      },
    },
  } as const,
});

export interface RowButtonProps {
  children?: ReactNode;
  onPress?(): void;
  onClick?(event: MouseEvent<HTMLButtonElement>): void;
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
  role?: "button" | "option" | "radio" | "row";
  "aria-selected"?: boolean;
  "aria-current"?: boolean | "page" | "location" | "true";
  tabIndex?: number;
  buttonRef?: Ref<HTMLButtonElement>;
  onMouseDown?(event: MouseEvent<HTMLButtonElement>): void;
  onMouseMove?(event: MouseEvent<HTMLButtonElement>): void;
  pressed?: boolean;
  vertical?: boolean;
  tone?: "plain" | "ok" | "warn" | "bad";
  type?: "button";
  active?: boolean;
  appearance?:
    | "row"
    | "outline"
    | "rail"
    | "card"
    | "tile"
    | "suggestion"
    | "reference"
    | "mapSearch"
    | "libraryRow"
    | "playerInfo"
    | "quote"
    | "onboarding"
    | "healthTile"
    | "mediaRow"
    | "listRow"
    | "exploreList";
  level?: number;
  ariaDisabled?: boolean;
  railOpen?: boolean;
  railLabel?: ReactNode;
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
  role,
  buttonRef,
  onMouseDown,
  onMouseMove,
  onClick,
  pressed,
  vertical,
  tone = "plain",
  type = "button",
  active,
  appearance = "row",
  level,
  ariaDisabled,
  railOpen,
  railLabel,
  ...rest
}: RowButtonProps) {
  const below = useBelow("md");
  const narrow = narrowNow ?? below;
  const template = narrow && narrowColumns ? narrowColumns : columns;
  const choosing = checked !== undefined;
  const current = !!selected && !choosing;
  return (
    <Row
      selected={current || !!pressed}
      strong={current && emphasis === "strong"}
      checked={!!checked}
      alignTop={align === "top"}
      flush={!!flush}
      quiet={!!quiet}
      vertical={!!vertical}
      tone={tone}
      active={!!active}
      visual={appearance}
      disabled={disabled}
      style={template ? { display: "grid", gridTemplateColumns: template } : undefined}
      render={
        <button
          type={type}
          ref={buttonRef}
          role={choosing ? "checkbox" : role}
          aria-checked={choosing ? !!checked : undefined}
          aria-pressed={pressed}
          aria-disabled={ariaDisabled}
          aria-current={rest["aria-current"] ?? (current ? true : undefined)}
          data-appearance={appearance === "row" ? undefined : appearance}
          data-level={level}
          data-expanded={railOpen ? "true" : undefined}
          data-active={active ? "true" : undefined}
          data-tone={tone}
          aria-busy={busy}
          aria-expanded={expanded}
          disabled={disabled}
          onMouseDown={onMouseDown}
          onMouseMove={onMouseMove}
          onClick={onClick}
          {...rest}
        />
      }
      onPress={disabled ? undefined : onPress}
    >
      {appearance === "rail" ? (
        <>
          <span data-rail-bar="" />
          <span data-rail-label="">{railLabel}</span>
        </>
      ) : (
        children
      )}
    </Row>
  );
}
