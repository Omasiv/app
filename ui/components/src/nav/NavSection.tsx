import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";

const Heading = styled(Text, {
  render: "h2",
  margin: 0,
  paddingHorizontal: "2",
  fontFamily: "body",
  fontSize: "label",
  fontWeight: "600",
  color: "$faint",
});

const List = styled(View, { render: "ul", margin: 0, padding: 0, gap: 1, listStyleType: "none" } as never);

/** A titled group of nav items. */
export function NavSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <View render="section" gap="1">
      <Heading>{title}</Heading>
      <List>{children}</List>
    </View>
  );
}
