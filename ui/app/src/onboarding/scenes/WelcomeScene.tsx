import { WELCOME } from "./beats";
import { FlowPath, Track, packet, reveal, typed, type Stop } from "./Track";
import { useSceneMotion } from "./useSceneMotion";

const COMMIT: Stop[] = [
  [0, { opacity: 0, y: 8 }],
  [34, { opacity: 0, y: 8 }],
  [40, { opacity: 1, y: 0 }],
  [92, { opacity: 1, y: 0 }],
  [98, { opacity: 0, y: 0 }],
  [100, { opacity: 0, y: 0 }],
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

// The cursor appears once the last line is typed (32%), then blinks until the loop ends.
function blink(from: number): Stop[] {
  const stops: Stop[] = [
    [0, { opacity: 0 }],
    [from - 1, { opacity: 0 }],
  ];
  for (let p = from; p < 98; p += 6) {
    stops.push([p, { opacity: 1 }], [p + 2, { opacity: 1 }], [p + 3, { opacity: 0 }]);
    if (p + 5 < 98) stops.push([p + 5, { opacity: 0 }]);
  }
  stops.push([100, { opacity: 0 }]);
  return stops;
}

const CURSOR = blink(33);

interface WelcomeSceneProps {
  // Forces the final frame (tests, reduced motion). Overrides the motion hook.
  still?: boolean;
}

// You write, it lands in your repository, your host builds the page. Loops for WELCOME.seconds;
// the still frame shows the finished picture with no "no server" marker and no cursor.
export function WelcomeScene({ still }: WelcomeSceneProps) {
  const motionOk = useSceneMotion().animate;
  const animate = still === undefined ? motionOk : !still;
  const secs = WELCOME.seconds;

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
        <Track animate={animate} seconds={secs} stops={typed(0, 8)}>
          <text className="sc-muted" x="24" y="76">
            ---
          </text>
          <text className="sc-text" x="24" y="92">
            title: Hello, world
          </text>
        </Track>
        <Track animate={animate} seconds={secs} stops={typed(8, 18)}>
          <text className="sc-muted" x="24" y="108">
            ---
          </text>
        </Track>
        <Track animate={animate} seconds={secs} stops={typed(18, 32)}>
          <text className="sc-text" x="24" y="132">
            Writing straight into
          </text>
          <text className="sc-text" x="24" y="147">
            my own repository.
          </text>
        </Track>
      </g>
      <Track animate={animate} seconds={secs} stops={CURSOR} onlyWhenAnimating>
        <rect className="sc-accent" x="132" y="137" width="2" height="12" />
      </Track>

      {/* commit chip */}
      <Track animate={animate} seconds={secs} stops={COMMIT}>
        <rect className="sc-chip" x="10" y="194" width="190" height="26" rx="13" />
        <text className="sc-accent-text" x="105" y="211" textAnchor="middle">
          Add hello-world · 3f9a1c
        </text>
      </Track>

      {/* file to repository */}
      <FlowPath animate={animate} className="sc-flow" d="M200 105 H350" />
      <Track
        animate={animate}
        seconds={secs}
        stops={packet(42, 18, 150)}
        ease="easeInOut"
        onlyWhenAnimating
      >
        <circle className="sc-accent" cx="205" cy="105" r="5" />
      </Track>

      {/* repository card */}
      <rect className="sc-box" x="350" y="30" width="150" height="150" rx="10" />
      <text className="sc-muted" x="364" y="52">
        your repository
      </text>
      <line className="sc-hair" x1="385" y1="80" x2="385" y2="150" />
      <circle className="sc-node" cx="385" cy="80" r="6" />
      <circle className="sc-node" cx="385" cy="115" r="6" />
      <Track animate={animate} seconds={secs} stops={DOT} className="sc-pop">
        <circle className="sc-accent" cx="385" cy="150" r="7" />
      </Track>
      <text className="sc-muted" x="400" y="84">
        main
      </text>

      {/* no server in between: only while the loop plays */}
      <Track animate={animate} seconds={secs} stops={NO_SERVER} onlyWhenAnimating>
        <rect className="sc-dashed" x="238" y="58" width="74" height="26" rx="6" />
        <text className="sc-muted" x="275" y="75" textAnchor="middle">
          no server
        </text>
        <line className="sc-strike" x1="238" y1="84" x2="312" y2="58" />
      </Track>

      {/* host build to site */}
      <FlowPath animate={animate} className="sc-flow" d="M500 105 H570" />
      <Track
        animate={animate}
        seconds={secs}
        stops={packet(66, 14, 120)}
        ease="easeInOut"
        onlyWhenAnimating
      >
        <circle className="sc-accent" cx="505" cy="105" r="5" />
      </Track>
      <rect className="sc-box" x="570" y="30" width="120" height="150" rx="10" />
      <text className="sc-muted" x="584" y="52">
        your site
      </text>
      <rect className="sc-screen" x="584" y="64" width="92" height="96" rx="5" />
      <Track animate={animate} seconds={secs} stops={reveal(80, 86)}>
        <rect className="sc-accent" x="592" y="74" width="60" height="7" rx="3" />
      </Track>
      <Track animate={animate} seconds={secs} stops={reveal(84, 90)}>
        <rect className="sc-line" x="592" y="90" width="76" height="4" rx="2" />
        <rect className="sc-line" x="592" y="100" width="70" height="4" rx="2" />
        <rect className="sc-line" x="592" y="110" width="52" height="4" rx="2" />
      </Track>
      <Track animate={animate} seconds={secs} stops={LIVE} className="sc-pop">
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
