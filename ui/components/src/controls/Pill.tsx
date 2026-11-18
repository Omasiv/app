import { styled, View } from "@tamagui/core";

/** The 34 px toolbar pill that groups controls. */
export const Pill = styled(View, {
  name: "Pill",
  flexDirection: "row",
  alignItems: "center",
  gap: "1",
  height: "pill",
  paddingHorizontal: "1",
  borderRadius: "pill",
  backgroundColor: "$glass",
  borderWidth: 1,
  borderColor: "$hair",
  boxShadow: "var(--shadow)",
});
