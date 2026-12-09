import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Help, Label } from "./parts";

const Row = styled(View, {
  name: "Field",
  flexDirection: "row",
  alignItems: "center",
  gap: "3",
  paddingVertical: "2.5",
  paddingHorizontal: "3",
  borderBottomWidth: 1,
  borderBottomColor: "$hair",
});

export interface FieldProps {
  /** The row's name, in the left column. */
  label?: ReactNode;
  /** A line under the control. */
  help?: ReactNode;
  /** Buttons at the row's end. */
  action?: ReactNode;
  /**
   * Where the label sits against a tall control: "center" (the default) in the middle of the row,
   * "start" on the control's first line. Use "start" for a row whose control is several lines, such
   * as a RadioGroup, and that has no action.
   */
  align?: "center" | "start";
  /** The hairline under the row. Turn it off where a group's rows sit under one divider of their own. */
  divider?: boolean;
  /**
   * The label's text starts at the row's edge, not inset by the label's own 10px to line up with
   * the text inside a control. Use it where the row sits under a heading that is flush with the row.
   */
  flushLabel?: boolean;
  /** The setting's name in the primary text colour, brighter than the muted default. */
  strongLabel?: boolean;
  /** The control sits at the row's right edge, not its left. */
  controlsEnd?: boolean;
  /** Tighter rows: 8px above and below instead of 10px. */
  dense?: boolean;
  /** A text value rather than a control (an element, not a string): inset it to line up with the help line. */
  plain?: boolean;
  children?: ReactNode;
}

/** A settings row: label | control and help | action. Put rows in a Panel. */
export function Field({
  label,
  help,
  action,
  align = "center",
  divider = true,
  flushLabel = false,
  strongLabel = false,
  controlsEnd = false,
  dense = false,
  plain = false,
  children,
}: FieldProps) {
  const top = align === "start";
  return (
    <Row
      alignItems={top ? "flex-start" : "center"}
      borderBottomWidth={divider ? 1 : 0}
      {...(dense ? { paddingVertical: "2" } : {})}
    >
      {label != null && (
        <View width={140} flexShrink={0} minHeight={top ? 20 : undefined} justifyContent="center">
          <Label
            color={strongLabel ? "$text" : "$muted"}
            {...(flushLabel ? { paddingLeft: 0 } : {})}
          >
            {label}
          </Label>
        </View>
      )}
      <View flex={1} gap="1" minWidth={0} {...(controlsEnd ? { alignItems: "flex-end" } : {})}>
        {/* Plain text lines up with the help line below; controls pad themselves. */}
        {plain || typeof children === "string" ? (
          <View paddingHorizontal="2.5">{children}</View>
        ) : (
          children
        )}
        {help && <Help>{help}</Help>}
      </View>
      {action && (
        <View
          className="pr-field-actions"
          flexShrink={0}
          flexDirection="row"
          alignItems="center"
          gap="2"
        >
          {action}
        </View>
      )}
    </Row>
  );
}
