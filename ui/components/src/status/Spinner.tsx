import { styled, View } from "@tamagui/core";

const Ring = styled(View, {
  name: "Spinner",
  width: 12,
  height: 12,
  borderRadius: 6,
  borderWidth: 2,
  borderColor: "$line",
  borderTopColor: "currentColor",
});

/** A busy indicator; the label is for screen readers. */
export function Spinner({ label = "Loading" }: { label?: string }) {
  return <Ring className="pr-spin" {...({ role: "progressbar", "aria-label": label, "aria-busy": true } as object)} />;
}
