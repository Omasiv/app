import { styled, Text } from "@tamagui/core";

/** A shortcut hint, e.g. ⌘K. */
export const Kbd = styled(Text, {
  name: "Kbd",
  render: "kbd",
  fontFamily: "mono",
  fontSize: "meta",
  color: "$faint",
  paddingHorizontal: 5,
  borderRadius: 5,
  borderWidth: 1,
  borderColor: "$line",
  backgroundColor: "$sunk",
  variants: {
    // One key of a shortcut shown as separate keys (the shortcuts list): square and raised.
    cap: {
      true: {
        display: "inline-flex",
        minWidth: 20,
        height: 20,
        borderBottomWidth: 2,
        alignItems: "center",
        justifyContent: "center",
        textAlign: "center",
        lineHeight: 17,
        color: "$text",
      },
    },
  } as const,
});
