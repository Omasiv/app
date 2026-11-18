import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";

const Row = styled(View, {
  name: "NavItem",
  render: "button",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  width: "100%",
  height: 30,
  paddingHorizontal: "2",
  borderRadius: "input",
  borderWidth: 0,
  backgroundColor: "transparent",
  cursor: "pointer",
  variants: {
    selected: { true: { backgroundColor: "$accentWeak" } },
  } as const,
});

const Label = styled(Text, {
  flex: 1,
  textAlign: "left",
  fontFamily: "body",
  fontSize: "body",
  color: "$text",
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap",
});

const Count = styled(Text, { fontFamily: "body", fontSize: "meta", color: "$faint" });

export interface NavItemProps {
  label: string;
  icon?: ReactNode;
  count?: number;
  selected?: boolean;
  onPress(): void;
}

/** One row of the side navigation. */
export function NavItem({ label, icon, count, selected, onPress }: NavItemProps) {
  return (
    <View render="li">
      <Row selected={!!selected} onPress={onPress} {...({ type: "button", "aria-current": selected ? "page" : undefined } as object)}>
        {icon}
        <Label color={selected ? "$accent" : "$text"}>{label}</Label>
        {count != null && <Count>{count}</Count>}
      </Row>
    </View>
  );
}
