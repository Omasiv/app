import type { ReactNode } from "react";
import { BEATS, type BeatId } from "./beats";
import { useSceneMotion } from "./useSceneMotion";

// Every step beat takes the same prop: `still` forces the final frame (tests, reduced motion).
export interface BeatProps {
  still?: boolean;
}

// Whether a beat animates: an explicit `still` wins, otherwise the motion hook decides.
export function useBeatAnimate(still?: boolean): boolean {
  const motionOk = useSceneMotion().animate;
  return still === undefined ? motionOk : !still;
}

interface BeatSvgProps {
  beat: BeatId;
  animate: boolean;
  children: ReactNode;
}

// The 300 x 130 picture frame shared by every step beat: its caption is the accessible name.
export function BeatSvg({ beat, animate, children }: BeatSvgProps) {
  return (
    <svg
      role="img"
      aria-label={BEATS[beat].caption}
      data-beat={beat}
      data-still={String(!animate)}
      viewBox="0 0 300 130"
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
