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
});
