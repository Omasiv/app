import { styled, Text, View } from "@tamagui/core";
import { SiteTile } from "./SiteTile";

const Row = styled(View, {
  name: "SiteNavItem",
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
  variants: { selected: { true: { backgroundColor: "$accent" } } } as const,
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

const Meta = styled(Text, { fontFamily: "body", fontSize: "meta", color: "$faint" });

export interface SiteNavItemProps {
  name: string;
  /** Unsent drafts. */
  drafts?: number;
  conflicts?: number;
  selected?: boolean;
  /** Icon strip: the tile only; the name stays as the accessible name. */
  compact?: boolean;
  onPress(): void;
}

/** A site in the side navigation: tile, name, draft count and a conflict dot. */
export function SiteNavItem({ name, drafts, conflicts, selected, compact, onPress }: SiteNavItemProps) {
  const conflict = !!conflicts && conflicts > 0;
  const hint = [drafts ? `${drafts} drafts` : "", conflict ? `${conflicts} conflicts` : ""].filter(Boolean).join(", ");
  return (
    <View render="li">
      <Row
        render={<button type="button" title={compact ? [name, hint].filter(Boolean).join(" · ") : undefined} />}
        selected={!!selected}
        onPress={onPress}
        aria-current={selected ? "page" : undefined}
        aria-label={compact ? name : undefined}
      >
        <SiteTile name={name} small={!compact} conflict={compact && conflict} />
        {!compact && (
          <>
            <Label color={selected ? "$accentInk" : "$text"}>{name}</Label>
            {conflict && <span className="pr-visually-hidden">{conflicts} conflicts</span>}
            {conflict && <Meta color="$red" aria-hidden>!</Meta>}
            {!!drafts && <Meta color={selected ? "$accentInk" : "$faint"}>{drafts}</Meta>}
          </>
        )}
      </Row>
    </View>
  );
}
