import type { ReactNode } from "react";

export interface PosterButtonProps {
  /** The picture. */
  image: string;
  /** What pressing it does, for a screen reader and the hover text: "Watch X on YouTube". */
  label: string;
  onPress(): void;
  /** The badge in the middle (a play triangle). */
  badge: ReactNode;
}

/** A picture to press, with a badge in the middle: a video thumbnail that opens the video. */
export function PosterButton({ image, label, onPress, badge }: PosterButtonProps) {
  return (
    <button
      type="button"
      className="ctl-poster"
      aria-label={label}
      title={label}
      onClick={onPress}
      style={{ backgroundImage: `url(${image.replace(/^http:\/\//i, "https://")})` }}
    >
      <span className="ctl-poster-badge" aria-hidden="true">
        {badge}
      </span>
    </button>
  );
}
