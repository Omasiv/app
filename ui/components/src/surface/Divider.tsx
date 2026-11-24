import type { ReactNode } from "react";
import { Text, View } from "@tamagui/core";

export interface DividerProps {
  orientation?: "horizontal" | "vertical";
  /** px kept clear at both ends of the line. */
  inset?: number;
  /**
   * A titled divider: `── Title ─────`, a short line, the title, then a line to the end. The title
   * is a heading (`as`, h3 by default), so a list's groups stay navigable by heading.
   */
  title?: ReactNode;
  /** Shown after the title, quieter (e.g. how many). */
  count?: ReactNode;
  as?: "h2" | "h3" | "h4";
  testID?: string;
}

const line = { flexShrink: 0, backgroundColor: "$hair", height: 1 } as const;

/** A 1px hairline between regions or groups: the flat page's only structure. */
export function Divider({
  orientation = "horizontal",
  inset,
  title,
  count,
  as = "h3",
  testID,
}: DividerProps) {
  if (title != null) {
    const H = as;
    return (
      <View
        testID={testID}
        flexDirection="row"
        alignItems="center"
        gap="2"
        marginHorizontal={inset}
      >
        <View {...line} width={12} aria-hidden />
        <Text
          render={<H />}
          margin={0}
          fontFamily="body"
          fontSize="label"
          fontWeight="600"
          color="$faint"
          whiteSpace="nowrap"
        >
          {title}
          {count != null && (
            <Text fontWeight="500" marginLeft={6}>
              {count}
            </Text>
          )}
        </Text>
        <View {...line} flex={1} aria-hidden />
      </View>
    );
  }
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
