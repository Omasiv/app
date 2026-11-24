import { styled, View } from "@tamagui/core";

/**
 * A region of the page. The page is flat, so a panel draws nothing of its own: no background,
 * border, radius or shadow. `floating` is the one elevated case (popovers, dialogs, toasts).
 */
export const Panel = styled(View, {
  name: "Panel",
  backgroundColor: "transparent",
  padding: "3",
  variants: {
    floating: {
      true: {
        backgroundColor: "$panel",
        borderRadius: "panel",
        borderWidth: 1,
        borderColor: "$hair",
        boxShadow: "var(--float)",
      },
    },
    /** A destructive block (remove, reset): a red rule along its top. */
    danger: { true: { borderTopWidth: 1, borderTopColor: "$red" } },
  } as const,
});

/** A card is a panel used for one item. */
export const Card = Panel;
