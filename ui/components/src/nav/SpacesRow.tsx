import { styled, Text, View } from "@tamagui/core";
import { SiteTile } from "./SiteTile";

const Row = styled(View, {
  name: "SpacesRow",
  render: "ul",
  flexDirection: "row",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "1",
  margin: 0,
  padding: 0,
  listStyleType: "none",
});

const Space = styled(View, {
  name: "Space",
  position: "relative",
  alignItems: "center",
  justifyContent: "center",
  width: 34,
  height: 34,
  borderRadius: 10,
  borderWidth: 0,
  backgroundColor: "transparent",
  cursor: "pointer",
  variants: {
    current: { true: { boxShadow: "0 0 0 2px var(--glass), 0 0 0 4px var(--accent)" } },
  } as const,
});

const Count = styled(Text, {
  position: "absolute",
  top: -4,
  right: -4,
  minWidth: 15,
  height: 15,
  borderRadius: 8,
  paddingHorizontal: 3,
  textAlign: "center",
  fontFamily: "body",
  fontSize: 9.5,
  fontWeight: "700",
  lineHeight: 15,
  color: "$win",
  backgroundColor: "$text",
});

const Divider = styled(View, { width: 1, height: 20, backgroundColor: "$line", marginHorizontal: 2 });

export interface SpaceSite {
  id: string;
  name: string;
  drafts?: number;
  conflicts?: number;
  /** Still being cloned. */
  cloning?: boolean;
}

export interface SpacesRowProps {
  sites: SpaceSite[];
  /** The site on screen; none while Home is. */
  currentId?: string;
  homeCurrent?: boolean;
  onHome(): void;
  onSite(id: string): void;
  onAdd(): void;
}

const HomeIcon = () => (
  <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
    <path d="M3 11l9-7 9 7" /><path d="M5 10v10h14V10" />
  </svg>
);
const PlusIcon = () => (
  <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
    <path d="M12 5v14M5 12h14" />
  </svg>
);

const label = (s: SpaceSite) =>
  [s.name, s.drafts ? `${s.drafts} drafts` : "", s.conflicts ? "conflict" : "", s.cloning ? "getting ready" : ""].filter(Boolean).join(", ");

/** Home, then a tile per site (current ringed, drafts counted, conflicts dotted), then Add. */
export function SpacesRow({ sites, currentId, homeCurrent, onHome, onSite, onAdd }: SpacesRowProps) {
  return (
    <Row aria-label="Spaces">
      <View render="li">
        <Space render={<button type="button" />} current={!!homeCurrent} onPress={onHome} aria-label="Home" aria-current={homeCurrent ? "page" : undefined}>
          <HomeIcon />
        </Space>
      </View>
      <Divider render="li" aria-hidden />
      {sites.map((s) => (
        <View render="li" key={s.id}>
          <Space render={<button type="button" title={s.name} />} current={s.id === currentId && !homeCurrent} onPress={() => onSite(s.id)} aria-label={label(s)} aria-current={s.id === currentId && !homeCurrent ? "page" : undefined}>
            <SiteTile name={s.name} conflict={!!s.conflicts} busy={s.cloning} dim={s.cloning} />
            {!!s.drafts && <Count aria-hidden>{s.drafts}</Count>}
          </Space>
        </View>
      ))}
      <View render="li">
        <Space render={<button type="button" />} onPress={onAdd} aria-label="Add site"><PlusIcon /></Space>
      </View>
    </Row>
  );
}
