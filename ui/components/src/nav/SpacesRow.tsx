import { styled, Text, View } from "@tamagui/core";
import { NavIcon } from "./NavIcon";
import { SiteTile } from "./SiteTile";

const Row = styled(View, {
  name: "SpacesRow",
  render: "ul",
  flexDirection: "row",
  // One line however many sites there are: it scrolls sideways instead of wrapping.
  flexWrap: "nowrap",
  alignItems: "center",
  gap: "1",
  // Room for the current tile's ring, which overflow would clip; the negative margin keeps alignment.
  margin: -4,
  padding: 4,
  listStyleType: "none",
  variants: { rail: { true: { flexDirection: "column", flexWrap: "nowrap" } } } as const,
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
    // Home and the Library are places, not sites: the current one is filled.
    filled: { true: { backgroundColor: "$accent" } },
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

const Divider = styled(View, {
  width: 1,
  height: 20,
  backgroundColor: "$line",
  marginHorizontal: 2,
  variants: {
    rail: { true: { width: 26, height: 1, marginHorizontal: 0, marginVertical: 4 } },
  } as const,
});

export interface SpaceSite {
  id: string;
  name: string;
  /** The site's favicon (a data: URL). */
  icon?: string;
  drafts?: number;
  conflicts?: number;
  /** Still being cloned. */
  cloning?: boolean;
  /** What it is doing now, for the hover and screen readers ("downloading a copy"). */
  status?: string;
}

export interface SpacesRowProps {
  sites: SpaceSite[];
  /** The site on screen; none while Home is. */
  currentId?: string;
  homeCurrent?: boolean;
  libraryCurrent?: boolean;
  readerCurrent?: boolean;
  onHome(): void;
  /** The Library is an account-wide space, next to Home and before the sites. */
  onLibrary(): void;
  /** The Reader is another account-wide space, after the Library. */
  onReader?(): void;
  onSite(id: string): void;
  onAdd(): void;
  /** The collapsed sidebar: one column. */
  rail?: boolean;
}

const label = (s: SpaceSite) =>
  [
    s.name,
    s.drafts ? `${s.drafts} drafts` : "",
    s.conflicts ? "conflict" : "",
    s.cloning ? s.status || "getting ready" : "",
  ]
    .filter(Boolean)
    .join(", ");

/** Home, then a tile per site (current ringed, drafts counted, conflicts dotted), then Add. */
export function SpacesRow({
  sites,
  currentId,
  homeCurrent,
  libraryCurrent,
  readerCurrent,
  onHome,
  onLibrary,
  onReader,
  onSite,
  onAdd,
  rail,
}: SpacesRowProps) {
  const atSite = (id: string) =>
    id === currentId && !homeCurrent && !libraryCurrent && !readerCurrent;
  return (
    <Row
      aria-label="Spaces"
      rail={!!rail}
      style={
        rail
          ? { overflowY: "auto", scrollbarWidth: "none" }
          : { overflowX: "auto", scrollbarWidth: "none", overscrollBehaviorX: "contain" }
      }
    >
      <View render="li">
        <Space
          render={<button type="button" />}
          filled={!!homeCurrent}
          onPress={onHome}
          aria-label="Home"
          aria-current={homeCurrent ? "page" : undefined}
        >
          <Text color={homeCurrent ? "$accentInk" : "$muted"}>
            <NavIcon name="home" />
          </Text>
        </Space>
      </View>
      <View render="li">
        <Space
          render={<button type="button" />}
          filled={!!libraryCurrent}
          onPress={onLibrary}
          aria-label="Library"
          aria-current={libraryCurrent ? "page" : undefined}
        >
          <Text color={libraryCurrent ? "$accentInk" : "$muted"}>
            <NavIcon name="library" />
          </Text>
        </Space>
      </View>
      {onReader && (
        <View render="li">
          <Space
            render={<button type="button" />}
            filled={!!readerCurrent}
            onPress={onReader}
            aria-label="Reader"
            aria-current={readerCurrent ? "page" : undefined}
          >
            <Text color={readerCurrent ? "$accentInk" : "$muted"}>
              <NavIcon name="feed" />
            </Text>
          </Space>
        </View>
      )}
      <Divider render="li" aria-hidden rail={!!rail} />
      {sites.map((s) => (
        <View render="li" key={s.id}>
          <Space
            render={<button type="button" title={s.status ? `${s.name} · ${s.status}` : s.name} />}
            current={atSite(s.id)}
            onPress={() => onSite(s.id)}
            aria-label={label(s)}
            aria-current={atSite(s.id) ? "page" : undefined}
          >
            <SiteTile
              name={s.name}
              icon={s.icon}
              conflict={!!s.conflicts}
              busy={s.cloning}
              dim={s.cloning}
            />
            {!!s.drafts && <Count aria-hidden>{s.drafts}</Count>}
          </Space>
        </View>
      ))}
      <View render="li">
        <Space render={<button type="button" />} onPress={onAdd} aria-label="Add site">
          <Text color="$muted">
            <NavIcon name="plus" />
          </Text>
        </Space>
      </View>
    </Row>
  );
}
