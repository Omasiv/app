import { BEATS } from "../beats";
import { Track, type Stop } from "../Track";
import { useSceneMotion } from "../useSceneMotion";

const SECS = BEATS.signin.seconds;

// The shackle lifts while the key comes in (0 to 52%), then drops back onto the lock.
const SHACKLE: Stop[] = [
  [0, { y: -7 }],
  [52, { y: -7 }],
  [62, { y: 0 }],
  [100, { y: 0 }],
];

// The key slides from the left into the lock, then is gone.
const KEY: Stop[] = [
  [0, { x: 0, opacity: 0 }],
  [10, { x: 0, opacity: 0 }],
  [18, { x: 0, opacity: 1 }],
  [52, { x: 95, opacity: 1 }],
  [60, { x: 95, opacity: 0 }],
  [100, { x: 95, opacity: 0 }],
];

// The check pops once the lock closes (62% to 70%), and stays until the loop ends.
const CHECK: Stop[] = [
  [0, { opacity: 0, scale: 0.4 }],
  [62, { opacity: 0, scale: 0.4 }],
  [70, { opacity: 1, scale: 1 }],
  [95, { opacity: 1, scale: 1 }],
  [100, { opacity: 0, scale: 1 }],
];

interface SignInBeatProps {
  // Forces the final frame (tests, reduced motion). Overrides the motion hook.
  still?: boolean;
}

// A key goes into the system keychain. Loops for BEATS.signin.seconds; the still frame shows
// the closed lock with its check and no key in flight.
export function SignInBeat({ still }: SignInBeatProps) {
  const motionOk = useSceneMotion().animate;
  const animate = still === undefined ? motionOk : !still;

  return (
    <svg
      role="img"
      aria-label={BEATS.signin.caption}
      data-beat="signin"
      data-still={String(!animate)}
      viewBox="0 0 300 130"
      className="sc-beat sc-beat-signin"
    >
      {/* person */}
      <circle className="sc-box" cx="40" cy="65" r="18" />
      <circle className="sc-line" cx="40" cy="60" r="6" />
      <path className="sc-person" d="M28 78 a12 10 0 0 1 24 0" />

      {/* keychain */}
      <rect className="sc-box" x="195" y="62" width="40" height="34" rx="6" />
      <Track animate={animate} seconds={SECS} stops={SHACKLE}>
        <path className="sc-shackle" d="M204 62 v-10 a11 11 0 0 1 22 0 v10" />
      </Track>
      <Track animate={animate} seconds={SECS} stops={KEY} onlyWhenAnimating>
        <circle className="sc-accent" cx="70" cy="65" r="6" />
        <rect className="sc-accent" x="76" y="63" width="22" height="4" rx="2" />
      </Track>
      <Track animate={animate} seconds={SECS} stops={CHECK} className="sc-pop">
        <circle className="sc-ok-bg" cx="215" cy="79" r="8" />
        <path className="sc-ok" d="M211 79 l3 3 l6 -7" />
      </Track>

      <text className="sc-muted" x="215" y="115" textAnchor="middle">
        system keychain
      </text>
    </svg>
  );
}
