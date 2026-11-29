import { BEATS, FOUND_LOCAL_CAPTION } from "../beats";
import { BeatSvg, useBeatAnimate, type BeatProps } from "../BeatSvg";
import { Track, type Stop } from "../Track";

const SECS = BEATS.found.seconds;

const RESTING = { opacity: 1, y: 0, scale: 1 };
const HIDDEN = { opacity: 0, y: 8, scale: 0.9 };

// A collection chip rises in, `delay` percent after the loop starts: hidden until 6% past its
// delay, fully there by 16% past it, and gone at the loop's end.
function chip(delay: number): Stop[] {
  return [
    [0, HIDDEN],
    [delay + 6, HIDDEN],
    [delay + 16, RESTING],
    [92, RESTING],
    [100, { ...RESTING, opacity: 0, y: 0 }],
  ];
}

// The start pill pulses once (40% to 56%) and stays until the loop ends.
const PILL: Stop[] = [
  [0, { opacity: 0, scale: 0.9 }],
  [40, { opacity: 0, scale: 0.9 }],
  [48, { opacity: 1, scale: 1.06 }],
  [56, { opacity: 1, scale: 1 }],
  [92, { opacity: 1, scale: 1 }],
  [100, { opacity: 0, scale: 1 }],
];

// Three collections appear one after another, then a single Start writing pill. Loops for
// BEATS.found.seconds; the still frame shows all three chips and the pill.
export function FoundBeat({ still, local }: BeatProps) {
  const animate = useBeatAnimate(still);

  return (
    <BeatSvg beat="found" animate={animate} caption={local ? FOUND_LOCAL_CAPTION : undefined}>
      <Track animate={animate} seconds={SECS} stops={chip(0)} className="sc-pop">
        <rect className="sc-box" x="20" y="14" width="150" height="26" rx="13" />
        <text className="sc-text" x="36" y="31">
          Blog
        </text>
        <text className="sc-muted" x="152" y="31" textAnchor="end">
          42
        </text>
      </Track>
      <Track animate={animate} seconds={SECS} stops={chip(6)} className="sc-pop">
        <rect className="sc-box" x="20" y="46" width="150" height="26" rx="13" />
        <text className="sc-text" x="36" y="63">
          Notes
        </text>
        <text className="sc-muted" x="152" y="63" textAnchor="end">
          12
        </text>
      </Track>
      <Track animate={animate} seconds={SECS} stops={chip(12)} className="sc-pop">
        <rect className="sc-box" x="20" y="78" width="150" height="26" rx="13" />
        <text className="sc-text" x="36" y="95">
          Pages
        </text>
        <text className="sc-muted" x="152" y="95" textAnchor="end">
          5
        </text>
      </Track>

      <Track animate={animate} seconds={SECS} stops={PILL} className="sc-pop">
        <rect className="sc-accent" x="188" y="46" width="96" height="30" rx="15" />
        <text className="sc-on-accent" x="236" y="65" textAnchor="middle">
          Start writing
        </text>
      </Track>
    </BeatSvg>
  );
}
