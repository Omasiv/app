import { BEATS } from "../beats";
import { BeatSvg, CheckMark, useBeatAnimate, type BeatProps } from "../BeatSvg";
import { Ring, Track, type Stop } from "../Track";

const SECS = BEATS.adding.seconds;

// A file leaves the host: it fades in at 8%, slides 96px to this computer by 55%, and fades out by
// 62%. `delay` starts it later in the loop, so the three files follow one another.
function fly(delay: number): Stop[] {
  const hidden = { x: 0, opacity: 0 };
  const lead: Stop[] =
    delay > 0
      ? [
          [0, hidden],
          [delay, hidden],
        ]
      : [[0, hidden]];
  return [
    ...lead,
    [delay + 8, { x: 0, opacity: 1 }],
    [delay + 55, { x: 96, opacity: 1 }],
    [delay + 62, { x: 96, opacity: 0 }],
    [100, { x: 96, opacity: 0 }],
  ];
}

// The check pops once the ring is full (80% to 96%), and stays until the loop ends.
const DONE: Stop[] = [
  [0, { opacity: 0, scale: 0.4 }],
  [72, { opacity: 0, scale: 0.4 }],
  [80, { opacity: 1, scale: 1 }],
  [96, { opacity: 1, scale: 1 }],
  [100, { opacity: 0, scale: 1 }],
];

// Files come down from the host while a ring fills on this computer, then a check. Loops for
// BEATS.adding.seconds; the still frame shows both nodes, the full ring and the check, with no
// files in flight.
export function AddingBeat({ still }: BeatProps) {
  const animate = useBeatAnimate(still);

  return (
    <BeatSvg beat="adding" animate={animate}>
      <rect className="sc-box" x="14" y="30" width="70" height="70" rx="8" />
      <text className="sc-muted" x="49" y="116" textAnchor="middle">
        host
      </text>
      <rect className="sc-box" x="200" y="30" width="86" height="70" rx="8" />
      <text className="sc-muted" x="243" y="116" textAnchor="middle">
        this computer
      </text>

      {/* files in flight: only while the loop plays */}
      <Track animate={animate} seconds={SECS} stops={fly(0)} ease="easeInOut" onlyWhenAnimating>
        <rect data-layer="file" className="sc-accent" x="92" y="46" width="12" height="15" rx="2" />
      </Track>
      <Track animate={animate} seconds={SECS} stops={fly(8)} ease="easeInOut" onlyWhenAnimating>
        <rect data-layer="file" className="sc-accent" x="92" y="64" width="12" height="15" rx="2" />
      </Track>
      <Track animate={animate} seconds={SECS} stops={fly(16)} ease="easeInOut" onlyWhenAnimating>
        <rect data-layer="file" className="sc-accent" x="92" y="82" width="12" height="15" rx="2" />
      </Track>

      <circle className="sc-ring-track" cx="243" cy="65" r="16" />
      <Ring
        animate={animate}
        seconds={SECS}
        drawnBy={70}
        cx={243}
        cy={65}
        r={16}
        className="sc-ring"
      />
      <Track animate={animate} seconds={SECS} stops={DONE} className="sc-pop">
        <CheckMark cx={243} cy={65} />
      </Track>
    </BeatSvg>
  );
}
