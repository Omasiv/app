import { BEATS } from "../beats";
import { Track, type Stop } from "../Track";
import { useSceneMotion } from "../useSceneMotion";

const SECS = BEATS.repository.seconds;

// The highlight starts on the first row (30px above its resting place on the second row), slides
// down to the second row by 40%, and stays there.
const HIGHLIGHT: Stop[] = [
  [0, { y: -30 }],
  [10, { y: -30 }],
  [40, { y: 0 }],
  [100, { y: 0 }],
];

// The check on the selected row pops in (42% to 50%).
const CHECK: Stop[] = [
  [0, { opacity: 0, scale: 0.3 }],
  [42, { opacity: 0, scale: 0.3 }],
  [50, { opacity: 1, scale: 1 }],
  [92, { opacity: 1, scale: 1 }],
  [100, { opacity: 0, scale: 1 }],
];

// The "main" chip slides in from the left once the row is picked (50% to 60%).
const BRANCH: Stop[] = [
  [0, { x: -8, opacity: 0 }],
  [50, { x: -8, opacity: 0 }],
  [60, { x: 0, opacity: 1 }],
  [92, { x: 0, opacity: 1 }],
  [100, { x: 0, opacity: 0 }],
];

interface RepositoryBeatProps {
  // Forces the final frame (tests, reduced motion). Overrides the motion hook.
  still?: boolean;
}

// A highlight moves to the second repository row; its check and the branch chip appear. Loops for
// BEATS.repository.seconds; the still frame shows the selected row with its check and chip.
export function RepositoryBeat({ still }: RepositoryBeatProps) {
  const motionOk = useSceneMotion().animate;
  const animate = still === undefined ? motionOk : !still;

  return (
    <svg
      role="img"
      aria-label={BEATS.repository.caption}
      data-beat="repository"
      data-still={String(!animate)}
      viewBox="0 0 300 130"
      className="sc-beat sc-beat-repository"
    >
      <rect className="sc-box" x="20" y="14" width="200" height="26" rx="6" />
      <rect className="sc-box" x="20" y="44" width="200" height="26" rx="6" />
      <rect className="sc-box" x="20" y="74" width="200" height="26" rx="6" />
      <text className="sc-text" x="32" y="31">
        my-blog
      </text>
      <text className="sc-text" x="32" y="61">
        notes
      </text>
      <text className="sc-text" x="32" y="91">
        docs-site
      </text>

      {/* highlight: drawn at its final row, shifted up for the start of the loop */}
      <Track animate={animate} seconds={SECS} stops={HIGHLIGHT}>
        <rect className="sc-highlight" x="20" y="44" width="200" height="26" rx="6" />
      </Track>
      <Track animate={animate} seconds={SECS} stops={CHECK} className="sc-pop">
        <circle className="sc-ok-bg" cx="200" cy="57" r="8" />
        <path className="sc-ok" d="M196 57 l3 3 l6 -7" />
      </Track>
      <Track animate={animate} seconds={SECS} stops={BRANCH}>
        <rect className="sc-chip" x="232" y="46" width="56" height="22" rx="11" />
        <text className="sc-accent-text" x="260" y="61" textAnchor="middle">
          main
        </text>
      </Track>
    </svg>
  );
}
