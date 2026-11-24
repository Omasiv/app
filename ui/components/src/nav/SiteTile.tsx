import { styled, Text, View } from "@tamagui/core";

// Tile colours from the design canvas; a site keeps its colour by name.
const TILE_COLORS = [
  "#2f6f5e",
  "#7a3e8f",
  "#a1562a",
  "#2252b8",
  "#8a5a00",
  "#a2345b",
  "#3d6b2e",
  "#475569",
];

/** The same name always gets the same colour. */
export function tileColor(name: string): string {
  let h = 0;
  for (const ch of name) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return TILE_COLORS[h % TILE_COLORS.length];
}

/** One or two letters for a site tile: "octocat/site" -> "OS", "Field Notes" -> "FN". */
export function tileInitials(name: string): string {
  const words = name.split(/[\s/_-]+/).filter(Boolean);
  if (words.length >= 2) return (words[0][0] + words[1][0]).toUpperCase();
  return name.slice(0, 2).toUpperCase();
}

const Frame = styled(View, {
  name: "SiteTile",
  alignItems: "center",
  justifyContent: "center",
  flexShrink: 0,
  position: "relative",
  width: 30,
  height: 30,
  borderRadius: 8,
  variants: {
    small: { true: { width: 20, height: 20, borderRadius: 6 } },
  } as const,
});

const Letters = styled(Text, {
  fontFamily: "body",
  fontWeight: "700",
  fontSize: 11,
  color: "#ffffff",
  variants: { small: { true: { fontSize: 9 } } } as const,
});

const Dot = styled(View, {
  name: "SiteTileDot",
  position: "absolute",
  top: -3,
  right: -3,
  width: 9,
  height: 9,
  borderRadius: 5,
  backgroundColor: "$red",
  borderWidth: 2,
  borderColor: "$panel",
});

export interface SiteTileProps {
  name: string;
  /** The site's favicon (a data: URL); shown in place of the initials. */
  icon?: string;
  small?: boolean;
  /** A conflict needs attention: shows a red dot. Say it in words next to the tile too. */
  conflict?: boolean;
  /** Dimmed, e.g. while the site is still being cloned. */
  dim?: boolean;
  /** Working on it (cloning): a turning ring around the tile. Say it in words next to the tile too. */
  busy?: boolean;
}

/** A site's coloured tile with its initials. Decorative: the name goes next to it. */
export function SiteTile({ name, icon, small, conflict, dim, busy }: SiteTileProps) {
  return (
    <Frame
      small={!!small}
      aria-hidden
      style={{ backgroundColor: icon ? "transparent" : tileColor(name), opacity: dim ? 0.6 : 1 }}
    >
      {icon ? (
        <img
          src={icon}
          alt=""
          style={{ width: "100%", height: "100%", objectFit: "contain", borderRadius: "inherit" }}
        />
      ) : (
        <Letters small={!!small}>{tileInitials(name)}</Letters>
      )}
      {busy && (
        <svg
          viewBox="0 0 36 36"
          width="100%"
          height="100%"
          aria-hidden
          style={{
            position: "absolute",
            inset: -3,
            width: "calc(100% + 6px)",
            height: "calc(100% + 6px)",
          }}
        >
          <circle
            cx="18"
            cy="18"
            r="16"
            fill="none"
            stroke="currentColor"
            strokeOpacity="0.2"
            strokeWidth="2"
          />
          <circle
            cx="18"
            cy="18"
            r="16"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeDasharray="30 100"
          >
            <animateTransform
              attributeName="transform"
              type="rotate"
              from="0 18 18"
              to="360 18 18"
              dur="1.2s"
              repeatCount="indefinite"
            />
          </circle>
        </svg>
      )}
      {conflict && <Dot />}
    </Frame>
  );
}
