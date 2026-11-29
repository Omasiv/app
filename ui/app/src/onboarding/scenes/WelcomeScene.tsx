import type { ReactNode } from "react";
import { motion } from "motion/react";
import { WELCOME } from "./beats";
import { useSceneMotion } from "./useSceneMotion";

type Frame = Record<string, number | string>;
// A keyframe: the percent of the loop it lands on, and the values there.
type Stop = readonly [percent: number, frame: Frame];

interface TrackProps {
  animate: boolean;
  stops: readonly Stop[];
  className?: string;
  seconds?: number;
  ease?: "linear" | "easeInOut";
  children: ReactNode;
}

// The pattern for every scene layer: a plain <g> in the final frame, or a motion <g> that loops
// through `stops` over the beat's length. Each stop names every property it animates, so the
// property arrays line up with `times`.
function Track({
  animate,
  stops,
  className,
  seconds = WELCOME.seconds,
  ease = "linear",
  children,
}: TrackProps) {
  if (!animate) return <g className={className}>{children}</g>;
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

const typed = (from: number, to: number): Stop[] => [
  [0, { clipPath: FROM_LEFT }],
  [from, { clipPath: FROM_LEFT }],
  [to, { clipPath: SHOWN }],
  [100, { clipPath: SHOWN }],
];

const reveal = (from: number, to: number): Stop[] => [
  [0, { clipPath: FROM_TOP }],
  [from, { clipPath: FROM_TOP }],
  [to, { clipPath: SHOWN }],
  [100, { clipPath: SHOWN }],
];

const COMMIT: Stop[] = [
  [0, { opacity: 0, y: 8 }],
  [34, { opacity: 0, y: 8 }],
  [40, { opacity: 1, y: 0 }],
  [92, { opacity: 1, y: 0 }],
  [98, { opacity: 0, y: 0 }],
  [100, { opacity: 0, y: 0 }],
];

const packet = (start: number, travel: number, distance: number): Stop[] => [
  [0, { x: 0, opacity: 0 }],
  [start, { x: 0, opacity: 0 }],
  [start + 3, { x: 0, opacity: 1 }],
  [start + travel, { x: distance, opacity: 1 }],
  [start + travel + 3, { x: distance, opacity: 0 }],
  [100, { x: distance, opacity: 0 }],
];

const DOT: Stop[] = [
  [0, { opacity: 0, scale: 0 }],
  [60, { opacity: 0, scale: 0 }],
  [66, { opacity: 1, scale: 1 }],
  [92, { opacity: 1, scale: 1 }],
  [98, { opacity: 0, scale: 0 }],
  [100, { opacity: 0, scale: 0 }],
];

const NO_SERVER: Stop[] = [
  [0, { opacity: 0 }],
  [44, { opacity: 0 }],
  [50, { opacity: 1 }],
  [62, { opacity: 1 }],
  [70, { opacity: 0 }],
  [100, { opacity: 0 }],
];

const LIVE: Stop[] = [
  [0, { opacity: 0, scale: 0.5 }],
  [88, { opacity: 0, scale: 0.5 }],
  [94, { opacity: 1, scale: 1 }],
  [98, { opacity: 1, scale: 1 }],
  [100, { opacity: 0, scale: 1 }],
];

const CURSOR: Stop[] = [
  [0, { opacity: 1 }],
  [50, { opacity: 1 }],
  [50, { opacity: 0 }],
  [100, { opacity: 0 }],
];

interface WelcomeSceneProps {
  // Forces the final frame (tests, reduced motion). Overrides the motion hook.
  still?: boolean;
}

// You write, it lands in your repository, your host builds the page. Loops for WELCOME.seconds;
// the still frame shows the finished picture with no "no server" marker and no cursor.
export function WelcomeScene({ still }: WelcomeSceneProps) {
  const motionOk = useSceneMotion().animate;
  const animate = still === undefined ? motionOk : !still;
  const flowPath = (d: string) =>
    animate ? (
      <motion.path
        className="sc-flow"
        d={d}
        initial={{ strokeDashoffset: 0 }}
        animate={{ strokeDashoffset: -12 }}
        transition={{ duration: 1, repeat: Infinity, ease: "linear" }}
      />
    ) : (
      <path className="sc-flow" d={d} />
    );

  return (
    <svg
      role="img"
      aria-label={WELCOME.caption}
      data-still={String(!animate)}
      viewBox="0 0 700 250"
      className="sc-welcome"
    >
      {/* file card */}
      <rect className="sc-box" x="10" y="30" width="190" height="150" rx="10" />
      <text className="sc-muted" x="24" y="52">
        posts/hello-world.md
      </text>
      <g className="sc-mono">
        <Track animate={animate} stops={typed(0, 8)}>
          <text className="sc-muted" x="24" y="76">
            ---
          </text>
          <text className="sc-text" x="24" y="92">
            title: Hello, world
          </text>
        </Track>
        <Track animate={animate} stops={typed(8, 18)}>
          <text className="sc-muted" x="24" y="108">
            ---
          </text>
        </Track>
        <Track animate={animate} stops={typed(18, 32)}>
          <text className="sc-text" x="24" y="132">
            Writing straight into
          </text>
          <text className="sc-text" x="24" y="147">
            my own repository.
          </text>
        </Track>
      </g>
      {animate && (
        <Track animate stops={CURSOR} seconds={0.9}>
          <rect className="sc-accent" x="132" y="137" width="2" height="12" />
        </Track>
      )}

      {/* commit chip */}
      <Track animate={animate} stops={COMMIT}>
        <rect className="sc-chip" x="10" y="194" width="190" height="26" rx="13" />
        <text className="sc-accent-text" x="105" y="211" textAnchor="middle">
          Add hello-world · 3f9a1c
        </text>
      </Track>

      {/* file to repository */}
      {flowPath("M200 105 H350")}
      {animate && (
        <Track animate stops={packet(42, 18, 150)} ease="easeInOut">
          <circle className="sc-accent" cx="205" cy="105" r="5" />
        </Track>
      )}

      {/* repository card */}
      <rect className="sc-box" x="350" y="30" width="150" height="150" rx="10" />
      <text className="sc-muted" x="364" y="52">
        your repository
      </text>
      <line className="sc-hair" x1="385" y1="80" x2="385" y2="150" />
      <circle className="sc-node" cx="385" cy="80" r="6" />
      <circle className="sc-node" cx="385" cy="115" r="6" />
      <Track animate={animate} stops={DOT} className="sc-pop">
        <circle className="sc-accent" cx="385" cy="150" r="7" />
      </Track>
      <text className="sc-muted" x="400" y="84">
        main
      </text>

      {/* no server in between: only while the loop plays */}
      {animate && (
        <Track animate stops={NO_SERVER}>
          <rect className="sc-dashed" x="238" y="58" width="74" height="26" rx="6" />
          <text className="sc-muted" x="275" y="75" textAnchor="middle">
            no server
          </text>
          <line className="sc-strike" x1="238" y1="84" x2="312" y2="58" />
        </Track>
      )}

      {/* host build to site */}
      {flowPath("M500 105 H570")}
      {animate && (
        <Track animate stops={packet(66, 14, 120)} ease="easeInOut">
          <circle className="sc-accent" cx="505" cy="105" r="5" />
        </Track>
      )}
      <rect className="sc-box" x="570" y="30" width="120" height="150" rx="10" />
      <text className="sc-muted" x="584" y="52">
        your site
      </text>
      <rect className="sc-screen" x="584" y="64" width="92" height="96" rx="5" />
      <Track animate={animate} stops={reveal(80, 86)}>
        <rect className="sc-accent" x="592" y="74" width="60" height="7" rx="3" />
      </Track>
      <Track animate={animate} stops={reveal(84, 90)}>
        <rect className="sc-line" x="592" y="90" width="76" height="4" rx="2" />
        <rect className="sc-line" x="592" y="100" width="70" height="4" rx="2" />
        <rect className="sc-line" x="592" y="110" width="52" height="4" rx="2" />
      </Track>
      <Track animate={animate} stops={LIVE} className="sc-pop">
        <circle className="sc-ok-bg" cx="648" cy="144" r="12" />
        <path className="sc-ok" d="M642 144 l4 4 l8 -9" />
      </Track>

      <text className="sc-muted" x="630" y="200" textAnchor="middle">
        Your host builds it, as always.
      </text>
      <text className="sc-muted" x="105" y="240" textAnchor="middle">
        You write.
      </text>
      <text className="sc-muted" x="425" y="200" textAnchor="middle">
        Publishing pushes.
      </text>
    </svg>
  );
}
