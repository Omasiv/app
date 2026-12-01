import { styled, Text, View } from "@tamagui/core";

/** Shared pieces of the form controls: label, help, error text and the input box. */
export const Label = styled(Text, {
  name: "FormLabel",
  fontFamily: "body",
  fontSize: "body",
  fontWeight: "500",
  color: "$text",
  // Lines up with the text inside the input box below (FormBox pads the same).
  paddingHorizontal: "2.5",
});

export const Help = styled(Text, {
  name: "FormHelp",
  fontFamily: "body",
  fontSize: 11,
  color: "$muted",
  paddingHorizontal: "2.5",
});

export const ErrorText = styled(Text, {
  name: "FormError",
  fontFamily: "body",
  fontSize: 12,
  color: "$red",
  paddingHorizontal: "2.5",
});

/** The box of a text input or select. */
export const Box = styled(View, {
  name: "FormBox",
  height: 30,
  paddingHorizontal: "2.5",
  borderRadius: 8,
  backgroundColor: "$sunk",
  borderWidth: 1,
  borderColor: "$hair",
  color: "$text",
  fontFamily: "body",
  fontSize: "body",
  outlineWidth: 0,
  width: "100%",
  variants: {
    invalid: { true: { borderColor: "$red" } },
    // Edited since it was loaded: an accent edge (invalid wins).
    changed: { true: { borderColor: "$accent" } },
    disabled: { true: { opacity: 0.5 } },
    size: {
      small: { height: 26, paddingHorizontal: 8, fontSize: 12 },
      default: { height: 30, paddingHorizontal: "2.5", fontSize: "body" },
    },
  } as const,
});

/** Visually hidden but read by screen readers. */
export const hidden = {
  position: "absolute",
  width: 1,
  height: 1,
  padding: 0,
  margin: -1,
  overflow: "hidden",
  clip: "rect(0 0 0 0)",
  whiteSpace: "nowrap",
  border: 0,
} as const;
