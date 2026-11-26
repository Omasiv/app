import { styled, Text, View } from "@tamagui/core";
import { useState } from "react";
import { useMediaQuery } from "../controls/web/useBelow";
import { Menu } from "../overlay/Menu";
import { Popover } from "../overlay/Popover";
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
    // Home and the Library are places, not sites: the current one is filled.
    filled: { true: { backgroundColor: "$accent" } },
  } as const,
});

const CurrentMark = styled(View, {
  position: "absolute",
  bottom: -3,
  alignSelf: "center",
  width: 12,
  height: 2,
  borderRadius: 1,
  backgroundColor: "$accent",
  pointerEvents: "none",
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
  color: "$panel",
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
  /** Only the Home, Library and Reader track (where the sites are listed elsewhere). */
  placesOnly?: boolean;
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

const SHORT_RAIL = "(max-height: 600px)";

/** Two rows: Home, Library and Reader; then a tile per site and a pinned Add button. */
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
  placesOnly,
}: SpacesRowProps) {
  const short = useMediaQuery(SHORT_RAIL);
  const places = [
    { label: "Home", icon: "home", current: homeCurrent, onSelect: onHome },
    { label: "Library", icon: "library", current: libraryCurrent, onSelect: onLibrary },
    ...(onReader
      ? [{ label: "Reader", icon: "feed", current: readerCurrent, onSelect: onReader } as const]
      : []),
  ] as const;
  const atSite = (id: string) =>
    id === currentId && !homeCurrent && !libraryCurrent && !readerCurrent;
  // Keep the selection mark, badges, and keyboard focus clear of the scroll edges.
  const scrollGutter = { padding: 4, margin: -4 };
  return (
    <View
      role="group"
      aria-label="Spaces"
      gap="2"
      style={rail ? { overflowY: "auto", scrollbarWidth: "none", ...scrollGutter } : undefined}
    >
      {rail && short ? (
        <View alignSelf="center">
          <Menu
            label="Places"
            icon={<NavIcon name="overview" />}
            placement="right"
            openOnHover
            items={places.map(({ label, current, onSelect }) => ({
              label,
              checked: !!current,
              onSelect,
            }))}
          />
        </View>
      ) : (
        <List aria-label="Places" rail={!!rail} track={!rail}>
          {places.map(({ label, icon, current, onSelect }) => (
            <View key={label} render="li" flex={rail ? undefined : 1}>
              <Space
                render={<button type="button" />}
                segment={!rail}
                filled={!!current}
                onPress={onSelect}
                aria-label={label}
                aria-current={current ? "page" : undefined}
              >
                <Text color={current ? "$accentInk" : "$muted"}>
                  <NavIcon name={icon} />
                </Text>
              </Space>
            </View>
          ))}
        </List>
      )}
      {placesOnly ? null : rail ? (
        <View borderTopWidth={1} borderColor="$line" paddingTop="1" alignItems="center">
          <SiteSwitcher
            sites={sites}
            current={sites.find((x) => atSite(x.id))}
            onSite={onSite}
            onAdd={onAdd}
          />
        </View>
      ) : (
        <View flexDirection="row" alignItems="center" gap="1">
          {/* The sites scroll sideways as they grow; Add stays pinned after them. */}
          <List
            aria-label="Sites"

            flexShrink={1}
            minWidth={0}
            style={{
              overflowX: "auto",
              scrollbarWidth: "none",
              overscrollBehaviorX: "contain",
              ...scrollGutter,
            }}
          >
            {sites.map((s) => (
              <View render="li" key={s.id}>
                <Space
                  render={
                    <button type="button" title={s.status ? `${s.name} · ${s.status}` : s.name} />
                  }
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
                  {atSite(s.id) && <CurrentMark aria-hidden />}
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
      )}
    </View>
  );
}

const Pick = styled(View, {
  name: "SiteSwitcherItem",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  height: 34,
  paddingHorizontal: "2",
  borderRadius: 8,
  borderWidth: 0,
  backgroundColor: { default: "transparent", hover: "$sunk", focus: "$sunk" },
  cursor: "pointer",
  variants: { on: { true: { backgroundColor: "$accentWeak" } } } as const,
});

/**
 * The collapsed rail's one site tile: the current site (or a sites icon), opening every site and
 * Add to its right, so the rail keeps its height however many sites there are.
 */
function SiteSwitcher({
  sites,
  current,
  onSite,
  onAdd,
}: {
  sites: SpaceSite[];
  current?: SpaceSite;
  onSite(id: string): void;
  onAdd(): void;
}) {
  const [open, setOpen] = useState(false);
  const pick = (fn: () => void) => () => {
    setOpen(false);
    fn();
  };
  const drafts = sites.reduce((n, x) => n + (x.drafts ?? 0), 0);
  return (
    <Popover
      open={open}
      onOpenChange={setOpen}
      placement="right"
      trigger={
        <Space
          render={
            <button
              type="button"
              aria-expanded={open}
              title={current ? `${current.name} · switch site` : "Sites"}
            />
          }
          aria-label={current ? `Switch site, ${current.name}` : "Sites"}
          onPress={() => setOpen(!open)}
        >
          {current ? (
            <SiteTile
              name={current.name}
              icon={current.icon}
              conflict={!!current.conflicts}
              busy={current.cloning}
              dim={current.cloning}
            />
          ) : (
            <Text color="$muted">
              <NavIcon name="site" />
            </Text>
          )}
          {current && <CurrentMark aria-hidden />}
          {!!drafts && <Count aria-hidden>{drafts}</Count>}
        </Space>
      }
    >
      <View role="menu" aria-label="Sites" minWidth={200} gap={1}>
        {sites.map((x) => (
          <Pick
            key={x.id}
            on={x.id === current?.id}
            render={<button type="button" role="menuitem" aria-label={label(x)} />}
            onPress={pick(() => onSite(x.id))}
          >
            <SiteTile name={x.name} icon={x.icon} conflict={!!x.conflicts} busy={x.cloning} />
            <Text fontFamily="body" fontSize={13} color="$text" flex={1} numberOfLines={1}>
              {x.name}
            </Text>
            {!!x.drafts && (
              <Text fontFamily="body" fontSize={11} color="$faint" aria-hidden>
                {x.drafts}
              </Text>
            )}
          </Pick>
        ))}
        <View height={1} backgroundColor="$line" marginVertical={4} />
        <Pick
          render={<button type="button" role="menuitem" aria-label="Add site" />}
          onPress={pick(onAdd)}
        >
          <Text color="$muted">
            <NavIcon name="plus" />
          </Text>
          <Text fontFamily="body" fontSize={13} color="$text">
            Add site
          </Text>
        </Pick>
      </View>
    </Popover>
  );
}
