import { View } from "@tamagui/core";

export interface DividerProps {
  orientation?: "horizontal" | "vertical";
  /** px kept clear at both ends of the line. */
  inset?: number;
  testID?: string;
}

/** A 1px hairline between regions or groups: the flat page's only structure. */
export function Divider({ orientation = "horizontal", inset, testID }: DividerProps) {
  const across = orientation === "horizontal";
  return (
    <View
      role="separator"
      aria-orientation={orientation}
      testID={testID}
      flexShrink={0}
      backgroundColor="$hair"
      {...(across
        ? { height: 1, alignSelf: "stretch", marginHorizontal: inset }
        : { width: 1, alignSelf: "stretch", marginVertical: inset })}
    />
  );
}
