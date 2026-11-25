import { useEffect, useState, type ReactNode } from "react";
import { View } from "@tamagui/core";

export interface CoverProps {
  /** The picture's address; older feeds give http, which the app page blocks, so it is upgraded. */
  src: string | undefined;
  /** Side length in px. */
  size?: number;
  /** Corner radius in px. */
  radius?: number;
  /** Shown when there is no picture or it fails to load; with none, nothing is drawn then. */
  fallback?: ReactNode;
}

/** A square picture (cover art, a thumbnail) that hides itself, or shows the fallback, if it breaks. */
export function Cover({ src, size = 44, radius = 8, fallback }: CoverProps) {
  const [failed, setFailed] = useState(false);
  useEffect(() => setFailed(false), [src]);
  const shown = src && !failed;
  if (!shown && fallback === undefined) return null;
  return (
    <View
      width={size}
      height={size}
      borderRadius={radius}
      backgroundColor="$sunk"
      overflow="hidden"
      flexShrink={0}
      alignItems="center"
      justifyContent="center"
      color="$faint"
      aria-hidden
    >
      {shown ? (
        <img
          src={src.replace(/^http:\/\//i, "https://")}
          alt=""
          loading="lazy"
          width={size}
          height={size}
          style={{ display: "block", objectFit: "cover" }}
          onError={() => setFailed(true)}
        />
      ) : (
        fallback
      )}
    </View>
  );
}
