import { styled, View } from "@tamagui/core";

/** A surface: panel colour, 14 px radius, hairline border, soft shadow. `floating` lifts it (popovers, dialogs, toasts). */
export const Panel = styled(View, {
  name: "Panel",
  backgroundColor: "$panel",
  borderRadius: "panel",
  borderWidth: 1,
  borderColor: "$hair",
  padding: "3",
  boxShadow: "var(--shadow)",
  variants: {
    floating: { true: { boxShadow: "var(--float)" } },
    /** A destructive block (remove, reset): a red border. */
    danger: { true: { borderColor: "$red" } },
  } as const,
});

/** A card is a panel used for one item. */
export const Card = Panel;
