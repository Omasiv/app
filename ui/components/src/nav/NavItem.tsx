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
    compact: {
      true: {
        width: 36,
        height: 36,
        justifyContent: "center",
        paddingHorizontal: 0,
        borderRadius: 10,
        position: "relative",
      },
    },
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

const Tag = styled(Text, { display: "inline-flex", alignItems: "center", opacity: 1 });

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

const Dot = styled(View, {
  position: "absolute",
  top: 4,
  right: 4,
  width: 9,
  height: 9,
  borderRadius: 5,
  backgroundColor: "$red",
  borderWidth: 2,
  borderColor: "$panel",
});

export interface NavItemProps {
  label: string;
  icon?: ReactNode;
  count?: number;
  alert?: number;
  /** What the alert means, as its tooltip and its spoken description ("Couldn't fetch: …"). */
  alertTitle?: string;
  selected?: boolean;
  compact?: boolean;
  /** A small label after the name, such as where a feed comes from. */
  tag?: ReactNode;
  onPress(): void;
}

/** One row of the side navigation. The current item is a solid accent. */
export function NavItem({
  label,
  icon,
  count,
  alert,
  alertTitle,
  selected,
  compact,
  tag,
  onPress,
}: NavItemProps) {
  const detail = useId();
  const note = alert ? (alertTitle ?? `${alert} to fix`) : count != null ? `${count}` : "";
  const ink = selected ? "$accentInk" : "$accent";
  return (
    <View render="li">
      <Row
        render={
          <button
            type="button"
            title={compact || alert ? [label, note].filter(Boolean).join(" · ") : undefined}
            aria-description={alert ? note : undefined}
            aria-describedby={note && !compact && !alert ? detail : undefined}
          />
        }
        selected={!!selected}
        compact={!!compact}
        onPress={onPress}
        aria-current={selected ? "page" : undefined}
        aria-label={label}
      >
        {icon && <Text color={ink}>{icon}</Text>}
        {!compact && <Label color={selected ? "$accentInk" : "$text"}>{label}</Label>}
        {!compact && tag ? <Tag color={selected ? "$accentInk" : "$muted"}>{tag}</Tag> : null}
        {!compact && alert ? (
          <Alert
            id={detail}
            color={selected ? "$accent" : "$red"}
            backgroundColor={selected ? "$accentInk" : "$redBg"}
          >
            {alert}
          </Alert>
        ) : null}
        {!compact && !alert && count != null ? (
          <Count id={detail} color={selected ? "$accentInk" : "$faint"}>
            {count}
          </Count>
        ) : null}
        {compact && !!alert && <Dot aria-hidden />}
      </Row>
    </View>
  );
}
