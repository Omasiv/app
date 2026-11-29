import type { ReactNode } from "react";
import { motion } from "motion/react";

export type Frame = Record<string, number | string>;
// A keyframe: the percent of the loop it lands on, and the values there.
export type Stop = readonly [percent: number, frame: Frame];

interface TrackProps {
  animate: boolean;
  stops: readonly Stop[];
  // Loop length in seconds: the beat's own length, never a default.
  seconds: number;
  className?: string;
  ease?: "linear" | "easeInOut";
  // Render nothing in the still frame (cursors, packets, markers that only exist while playing).
  onlyWhenAnimating?: boolean;
  children: ReactNode;
}

// The pattern for every scene layer: a plain <g> in the final frame, or a motion <g> that loops
// through `stops` over `seconds`. Each stop names every property it animates, so the property
// arrays line up with `times`.
export function Track({
  animate,
  stops,
  seconds,
  className,
  ease = "linear",
  onlyWhenAnimating = false,
  children,
}: TrackProps) {
  if (!animate) return onlyWhenAnimating ? null : <g className={className}>{children}</g>;
  const props = Object.keys(stops[0][1]);
  const frames = Object.fromEntries(props.map((p) => [p, stops.map(([, f]) => f[p])]));
  return (
    <motion.g
      className={className}
      initial={stops[0][1]}
      animate={frames}
      transition={{
        duration: seconds,
        repeat: Infinity,
        ease,
        times: stops.map(([pct]) => pct / 100),
      }}
    >
      {children}
    </motion.g>
  );
}

const SHOWN = "inset(0 0 0 0)";
const FROM_LEFT = "inset(0 100% 0 0)";
const FROM_TOP = "inset(0 0 100% 0)";

function wipe(hidden: string, from: number, to: number): Stop[] {
  return [
    [0, { clipPath: hidden, opacity: 1 }],
    [from, { clipPath: hidden, opacity: 1 }],
    [to, { clipPath: SHOWN, opacity: 1 }],
    [98, { clipPath: SHOWN, opacity: 1 }],
    [100, { clipPath: SHOWN, opacity: 0 }],
  ];
}

// Text typed in from the left between two percents, then faded out at the end of the loop.
export const typed = (from: number, to: number): Stop[] => wipe(FROM_LEFT, from, to);

// A block drawn in from the top between two percents, then faded out at the end of the loop.
export const reveal = (from: number, to: number): Stop[] => wipe(FROM_TOP, from, to);

// A dot that appears at `start`, slides `distance` px over `travel` percent, then disappears.
export const packet = (start: number, travel: number, distance: number): Stop[] => [
  [0, { x: 0, opacity: 0 }],
  [start, { x: 0, opacity: 0 }],
  [start + 3, { x: 0, opacity: 1 }],
  [start + travel, { x: distance, opacity: 1 }],
  [start + travel + 3, { x: distance, opacity: 0 }],
  [100, { x: distance, opacity: 0 }],
];

// A dashed path whose dashes march along it. Still, it is a plain dashed line.
export function FlowPath({
  animate,
  d,
  className,
}: {
  animate: boolean;
  d: string;
  className: string;
}) {
  if (!animate) return <path className={className} d={d} />;
  return (
    <motion.path
      className={className}
      d={d}
      initial={{ strokeDashoffset: 0 }}
      animate={{ strokeDashoffset: -12 }}
      transition={{ duration: 1, repeat: Infinity, ease: "linear" }}
    />
  );
}
