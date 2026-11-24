import { styled, Text, View } from "@tamagui/core";
import { NavIcon } from "./NavIcon";
import { SiteTile } from "./SiteTile";

const List = styled(View, {
  name: "SpacesRow",
  render: "ul",
  flexDirection: "row",
  flexWrap: "nowrap",
  alignItems: "center",
  gap: "1",
  margin: 0,
  padding: 0,
  listStyleType: "none",
  variants: {
    rail: { true: { flexDirection: "column" } },
    // The places as one segmented track, each an equal share.
    track: {
      true: { gap: 2, padding: 3, borderRadius: 12, backgroundColor: "$sunk" },
    },
  } as const,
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
    segment: { true: { width: "100%", height: 28, borderRadius: 9 } },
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

/** Two rows: Home, Library and Reader; then a tile per site (current ringed, drafts counted, conflicts dotted) and Add, pinned. */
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
  // Room for the current tile's ring, which a scrolling list would clip.
  const ring = { padding: 4, margin: -4 };
  return (
    <View
      role="group"
      aria-label="Spaces"
      gap="2"
      style={rail ? { overflowY: "auto", scrollbarWidth: "none", ...ring } : undefined}
    >
      <List aria-label="Places" rail={!!rail} track={!rail}>
        <View render="li" flex={rail ? undefined : 1}>
          <Space
            render={<button type="button" />}
            segment={!rail}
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
        <View render="li" flex={rail ? undefined : 1}>
          <Space
            render={<button type="button" />}
            segment={!rail}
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
          <View render="li" flex={rail ? undefined : 1}>
            <Space
              render={<button type="button" />}
              segment={!rail}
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
      </List>
      <View
        flexDirection={rail ? "column" : "row"}
        alignItems="center"
        gap="1"
        borderTopWidth={rail ? 1 : 0}
        borderColor="$line"
        paddingTop={rail ? "1" : 0}
      >
        {/* The sites scroll sideways as they grow; Add stays pinned after them. */}
        <List
          aria-label="Sites"
          rail={!!rail}
          flexShrink={1}
          minWidth={0}
          style={
            rail
              ? undefined
              : {
                  overflowX: "auto",
                  scrollbarWidth: "none",
                  overscrollBehaviorX: "contain",
                  ...ring,
                }
          }
        >
          {sites.map((s) => (
            <View render="li" key={s.id}>
              <Space
                render={
                  <button type="button" title={s.status ? `${s.name} · ${s.status}` : s.name} />
                }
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
        </List>
        <View>
          <Space render={<button type="button" />} onPress={onAdd} aria-label="Add site">
            <Text color="$muted">
              <NavIcon name="plus" />
            </Text>
          </Space>
        </View>
      </View>
    </View>
  );
}
