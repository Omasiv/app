import { BEATS } from "../beats";
import { BeatSvg, CheckMark, useBeatAnimate, type BeatProps } from "../BeatSvg";
import { Track, sweep, type Stop } from "../Track";

const SECS = BEATS.local.seconds;

// The scan line reads the folder's files in place, from 6% to 60%, as in the setup beat.
const SCAN = sweep(6, 60, 100);

// The check pops once the scan is done (66% to 74%), and stays until the loop ends.
const CHECK: Stop[] = [
  [0, { opacity: 0, scale: 0.4 }],
  [66, { opacity: 0, scale: 0.4 }],
  [74, { opacity: 1, scale: 1 }],
  [95, { opacity: 1, scale: 1 }],
  [100, { opacity: 0, scale: 1 }],
];

// A scan line reads your folder where it is: no host, no sign-in. Loops for BEATS.local.seconds;
// the still frame shows the folder with its files and check, and no scan line.
export function LocalBeat({ still }: BeatProps) {
  const animate = useBeatAnimate(still);

  return (
    <BeatSvg beat="local" animate={animate}>
      <rect className="sc-box" x="40" y="12" width="170" height="108" rx="8" />
      <text className="sc-muted" x="54" y="34">
        your folder
      </text>
      <g className="sc-tree">
        <text x="54" y="56">
          posts/
        </text>
        <text x="68" y="74">
          hello.md
        </text>
        <text x="68" y="92">
          about.md
        </text>
        <text x="54" y="110">
          config.toml
        </text>
      </g>

      <Track animate={animate} seconds={SECS} stops={SCAN} ease="easeInOut" onlyWhenAnimating>
        <rect
          data-layer="scan"
          className="sc-accent"
          x="44"
          y="14"
          width="162"
          height="3"
          rx="1.5"
        />
      </Track>
      <Track animate={animate} seconds={SECS} stops={CHECK} className="sc-pop">
        <CheckMark cx={194} cy={34} />
      </Track>
    </BeatSvg>
  );
}
