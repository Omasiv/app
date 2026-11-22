import { Fragment, useEffect } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Badge, Kbd } from "@pressroom/components";
import type { Ranked } from "../search";

const Frame = styled(View, {
  name: "PaletteRow",
  flexDirection: "row",
  alignItems: "center",
  gap: "2.5",
  paddingVertical: 7,
  paddingHorizontal: 10,
  borderRadius: 10,
  cursor: "pointer",
  variants: { selected: { true: { backgroundColor: "$accent" } } } as const,
});
const Title = styled(Text, {
  fontFamily: "body",
  fontSize: "body",
  fontWeight: "600",
  color: "$text",
  variants: { selected: { true: { color: "$accentInk" } } } as const,
});
const Sub = styled(Text, {
  fontFamily: "body",
  fontSize: 12,
  color: "$muted",
  variants: { selected: { true: { color: "$accentInk", opacity: 0.8 } } } as const,
});

/** The title with matched ranges in <mark>. */
function Highlighted({ text, ranges }: { text: string; ranges: [number, number][] }) {
  const parts: React.ReactNode[] = [];
  let at = 0;
  ranges.forEach(([s, e], i) => {
    if (s > at) parts.push(<Fragment key={`t${i}`}>{text.slice(at, s)}</Fragment>);
    parts.push(
      <mark key={`m${i}`} className="pr-match">
        {text.slice(s, e)}
      </mark>,
    );
    at = e;
  });
  if (at < text.length) parts.push(<Fragment key="end">{text.slice(at)}</Fragment>);
  return <>{parts}</>;
}

export interface RowProps {
  id: string;
  ranked: Ranked;
  selected: boolean;
  onHover(): void;
  onRun(): void;
}

/** One result: title with highlights, subtitle, badge and shortcut. */
export function Row({ id, ranked: { item, highlight, sub }, selected, onHover, onRun }: RowProps) {
  // The arrow keys can move the selection off the visible part of the list: follow it.
  // "nearest" leaves a row already in view (e.g. under the pointer) where it is.
  useEffect(() => {
    if (selected) document.getElementById(id)?.scrollIntoView?.({ block: "nearest" });
  }, [selected, id]);
  return (
    <Frame
      id={id}
      role="option"
      aria-selected={selected}
      selected={selected}
      onMouseMove={onHover}
      onPress={onRun}
    >
      <View flex={1} minWidth={0}>
        <Title selected={selected}>
          <Highlighted text={item.title} ranges={highlight} />
        </Title>
        {sub ? (
          <Sub selected={selected} numberOfLines={1}>
            <Highlighted text={sub.text} ranges={sub.highlight} />
          </Sub>
        ) : (
          item.subtitle && (
            <Sub selected={selected} numberOfLines={1}>
              {item.subtitle}
            </Sub>
          )
        )}
      </View>
      {item.on && (
        <Text
          aria-label="On"
          fontSize={11}
          fontWeight="700"
          color={selected ? "$accentInk" : "$accent"}
          paddingHorizontal={7}
          paddingVertical={2}
          borderRadius={6}
          borderWidth={1}
          borderColor={selected ? "$accentInk" : "$accent"}
        >
          ✓ On
        </Text>
      )}
      {item.badge && <Badge state={item.badge.state}>{item.badge.label}</Badge>}
      {item.keys && <Kbd>{item.keys}</Kbd>}
    </Frame>
  );
}
