import { useId, type ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";

const Row = styled(View, {
  name: "NavItem",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  width: "100%",
  height: "row",
  paddingHorizontal: "2",
  borderRadius: "input",
  borderWidth: 0,
  backgroundColor: "transparent",
  cursor: "pointer",
  variants: {
    selected: { true: { backgroundColor: "$accent" } },
    compact: { true: { width: 36, height: 36, justifyContent: "center", paddingHorizontal: 0, borderRadius: 10, position: "relative" } },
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

const Alert = styled(Text, {
  fontFamily: "body",
  fontSize: 10.5,
  fontWeight: "700",
  color: "$red",
  backgroundColor: "$redBg",
  borderRadius: 8,
  paddingHorizontal: 6,
});

const Dot = styled(View, { position: "absolute", top: 4, right: 4, width: 9, height: 9, borderRadius: 5, backgroundColor: "$red", borderWidth: 2, borderColor: "$panel" });

export interface NavItemProps {
  label: string;
  /** An icon, usually a `NavIcon`; it takes the accent colour, or the ink colour when selected. */
  icon?: ReactNode;
  /** A quiet count after the label (entries, drafts). Read out as part of the name's description. */
  count?: number;
  /** Something needs fixing: a red badge with the number (health issues). */
  alert?: number;
  selected?: boolean;
  /** Icon strip: just the icon; the label stays as the accessible name and tooltip. */
  compact?: boolean;
  onPress(): void;
}

/** One row of the side navigation. The current item is a solid accent. */
export function NavItem({ label, icon, count, alert, selected, compact, onPress }: NavItemProps) {
  const detail = useId();
  const note = alert ? `${alert} to fix` : count != null ? `${count}` : "";
  const ink = selected ? "$accentInk" : "$accent";
  return (
    <View render="li">
      <Row
        render={<button type="button" title={compact ? [label, note].filter(Boolean).join(" · ") : undefined} aria-describedby={note && !compact ? detail : undefined} />}
        selected={!!selected}
        compact={!!compact}
        onPress={onPress}
        aria-current={selected ? "page" : undefined}
        aria-label={label}
      >
        {icon && <Text color={ink}>{icon}</Text>}
        {!compact && <Label color={selected ? "$accentInk" : "$text"}>{label}</Label>}
        {!compact && alert ? <Alert id={detail} color={selected ? "$accent" : "$red"} backgroundColor={selected ? "$accentInk" : "$redBg"}>{alert}</Alert> : null}
        {!compact && !alert && count != null ? <Count id={detail} color={selected ? "$accentInk" : "$faint"}>{count}</Count> : null}
        {compact && !!alert && <Dot aria-hidden />}
      </Row>
    </View>
  );
}
