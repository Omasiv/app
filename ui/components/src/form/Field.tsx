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
  children?: ReactNode;
}

/** A settings row: label | control and help | action. Put rows in a Panel. */
export function Field({ label, help, action, align = "center", children }: FieldProps) {
  const top = align === "start";
  return (
    <Row alignItems={top ? "flex-start" : "center"}>
      {label != null && (
        <View width={140} flexShrink={0} minHeight={top ? 20 : undefined} justifyContent="center">
          <Label color="$muted">{label}</Label>
        </View>
      )}
      <View flex={1} gap="1" minWidth={0}>
        {/* Plain text lines up with the help line below; controls pad themselves. */}
        {typeof children === "string" ? <View paddingHorizontal="2.5">{children}</View> : children}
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
