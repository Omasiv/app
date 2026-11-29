import type { ReactNode } from "react";
import { BEATS, type BeatId } from "./beats";
import { useSceneMotion } from "./useSceneMotion";

// Every step beat takes the same prop: `still` forces the final frame (tests, reduced motion).
export interface BeatProps {
  still?: boolean;
  /** The add-site choice was a local folder (only the found beat changes with it). */
  local?: boolean;
}

// Whether a beat animates: an explicit `still` wins, otherwise the motion hook decides.
export function useBeatAnimate(still?: boolean): boolean {
  const motionOk = useSceneMotion().animate;
  return still === undefined ? motionOk : !still;
}

interface BeatSvgProps {
  beat: BeatId;
  animate: boolean;
  /** Overrides the beat's caption when the beat's text depends on the choice (found, local). */
  caption?: string;
  children: ReactNode;
}

// Each beat's viewBox crops the shared 130-unit-tall frame horizontally to its art, so the art's
// left edge is the frame's left edge (preserveAspectRatio xMinYMid keeps it there).
export const BEAT_VIEWBOX: Record<BeatId, string> = {
  signin: "21 0 235 130",
  repository: "19 0 270 130",
  setup: "39 0 242 130",
  adding: "13 0 274 130",
  found: "19 0 266 130",
  local: "39 0 172 130",
};

// The picture frame shared by every step beat: its caption is the accessible name.
export function BeatSvg({ beat, animate, caption, children }: BeatSvgProps) {
  return (
    <svg
      role="img"
      aria-label={caption ?? BEATS[beat].caption}
      data-beat={beat}
      data-still={String(!animate)}
      viewBox={BEAT_VIEWBOX[beat]}
      preserveAspectRatio="xMinYMid meet"
      className="sc-beat"
    >
      {children}
    </svg>
  );
}

interface CheckMarkProps {
  cx: number;
  cy: number;
}

// A green disc with a tick, centred on (cx, cy). Drawn inside a Track that pops it in.
export function CheckMark({ cx, cy }: CheckMarkProps) {
  return (
    <>
      <circle className="sc-ok-bg" cx={cx} cy={cy} r="8" />
      <path className="sc-ok" d={`M${cx - 4} ${cy} l3 3 l6 -7`} />
    </>
  );
}
