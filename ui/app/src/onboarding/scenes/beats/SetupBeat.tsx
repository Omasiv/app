import { BEATS } from "../beats";
import { BeatSvg, useBeatAnimate, type BeatProps } from "../BeatSvg";
import { Track, type Stop } from "../Track";

const SECS = BEATS.setup.seconds;

// The scan line sweeps down the file tree from 6% to 60%, then fades out.
const SCAN: Stop[] = [
  [0, { y: 0, opacity: 0 }],
  [6, { y: 0, opacity: 0.7 }],
  [60, { y: 100, opacity: 0.7 }],
  [66, { y: 100, opacity: 0 }],
  [100, { y: 100, opacity: 0 }],
];

// The "Hugo found" badge pops in once the scan is done (62% to 70%).
const BADGE: Stop[] = [
  [0, { opacity: 0, scale: 0.4 }],
  [62, { opacity: 0, scale: 0.4 }],
  [70, { opacity: 1, scale: 1 }],
  [94, { opacity: 1, scale: 1 }],
  [100, { opacity: 0, scale: 1 }],
];

// A scan line reads the site's folders and recognises the generator. Loops for BEATS.setup.seconds;
// the still frame shows the file tree with the "Hugo found" badge and no scan line.
export function SetupBeat({ still }: BeatProps) {
  const animate = useBeatAnimate(still);

  return (
    <BeatSvg beat="setup" animate={animate}>
      <rect className="sc-box" x="40" y="12" width="150" height="108" rx="8" />
      <g className="sc-tree">
        <text x="54" y="34">
          content/
        </text>
        <text x="68" y="52">
          blog/
        </text>
        <text x="68" y="70">
          notes/
        </text>
        <text x="54" y="88">
          config.toml
        </text>
        <text x="54" y="106">
          themes/
        </text>
      </g>

      <Track animate={animate} seconds={SECS} stops={SCAN} ease="easeInOut" onlyWhenAnimating>
        <rect
          data-layer="scan"
          className="sc-accent"
          x="44"
          y="14"
          width="142"
          height="3"
          rx="1.5"
        />
      </Track>
      <Track animate={animate} seconds={SECS} stops={BADGE} className="sc-pop">
        <rect className="sc-chip" x="206" y="48" width="74" height="26" rx="13" />
        <text className="sc-accent-text" x="243" y="65" textAnchor="middle">
          Hugo found
        </text>
      </Track>
    </BeatSvg>
  );
}
