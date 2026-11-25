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
  children?: ReactNode;
}

/** A settings row: label | control and help | action. Put rows in a Panel. */
export function Field({ label, help, action, children }: FieldProps) {
  return (
    <Row>
      {label != null && (
        <View width={140} flexShrink={0}>
          <Label color="$muted">{label}</Label>
        </View>
      )}
      <View flex={1} gap="1" minWidth={0}>
        {children}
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
