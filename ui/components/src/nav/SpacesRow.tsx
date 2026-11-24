import { styled, Text, View } from "@tamagui/core";
import { useState } from "react";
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
  placesOnly,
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
              ...ring,
            }}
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
          current={!!current}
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
