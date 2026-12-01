import { useCommands } from "@omasiv/commands";
import { Button, Kbd } from "@omasiv/components";
import { useEffect, useRef, type CSSProperties } from "react";
import { CancelAction } from "./CancelAction";

const LETTERS = Array.from("omasiv");

/** An animation's start and length, in ms. The timings are the welcome design's motion spec. */
function beat(delay: number, duration: number): CSSProperties {
  return { animationDelay: `${delay}ms`, animationDuration: `${duration}ms` };
}

export interface IntroStepProps {
  /** Goes on to the sign-in choices, then the add-site steps. */
  onStart(): void;
}

/**
 * The first screen of a first run, full window: the name rises letter by letter in the middle,
 * then settles to the top while the rule draws and the lines come in. Reduced motion shows the
 * final frame at once.
 */
export function IntroStep({ onStart }: IntroStepProps) {
  const head = useRef<HTMLHeadingElement>(null);
  useEffect(() => head.current?.focus(), []);
  // The Get started key hint is Enter; this screen is the only one open while it shows.
  useCommands([
    {
      id: "onboarding.intro.start",
      title: "Get started",
      keys: "Enter",
      palette: false,
      run: onStart,
    },
  ]);
  return (
    <section className="as-intro-screen" aria-labelledby="as-intro-title">
      <svg
        className="as-intro-bg"
        viewBox="0 0 1100 700"
        preserveAspectRatio="xMidYMid slice"
        aria-hidden="true"
      >
        <g className="as-intro-ruled">
          {[190, 234, 278, 322, 366, 410, 454, 498, 542, 586].map((y) => (
            <line key={y} x1="0" x2="1100" y1={y} y2={y} />
          ))}
        </g>
        <line className="as-intro-base" x1="0" y1="630" x2="1100" y2="630" />
        {[740, 840, 940, 1040].map((x) => (
          <circle key={x} className="as-intro-node" cx={x} cy="630" r="6" />
        ))}
        <g className="as-intro-file" style={beat(703, 422)}>
          <line className="as-intro-stem" x1="940" y1="600" x2="940" y2="622" />
          <rect className="as-intro-page" x="908" y="512" width="64" height="84" rx="7" />
          <path className="as-intro-lines" d="M920 532h20M920 550h40M920 564h34M920 578h40" />
        </g>
      </svg>
      <div className="as-intro-col">
        <div className="as-intro-mark" style={beat(1250, 700)}>
          <h1 id="as-intro-title" ref={head} tabIndex={-1} className="as-intro-name">
            <span className="as-sr">omasiv</span>
            <span aria-hidden="true">
              {LETTERS.map((letter, i) => (
                <span key={i} className="as-letter" style={beat(i * 70, 520)}>
                  {letter}
                </span>
              ))}
            </span>
          </h1>
          <span className="as-intro-rule" style={beat(1900, 500)} aria-hidden="true" />
        </div>
        <div className="as-intro-dict">
          <div className="as-intro-entry as-lift" style={beat(1800, 380)}>
            <div className="as-intro-word">
              <em>oma</em>
              <span className="as-intro-ipa">[ˈomɑ]</span>
            </div>
            <div className="as-intro-gloss">
              <span className="as-intro-pos">adj.</span>my
            </div>
          </div>
          <div className="as-intro-entry as-lift" style={beat(1960, 420)}>
            <div className="as-intro-word">
              <em>sivu</em>
              <span className="as-intro-ipa">[ˈsiʋu]</span>
            </div>
            <div className="as-intro-gloss">
              <span className="as-intro-pos">n.</span>page
            </div>
          </div>
        </div>
        <p className="as-intro-lede as-lift" style={beat(2100, 420)}>
          Your site is a set of Markdown files in a git repository.
        </p>
        <p className="as-intro-note as-lift" style={beat(2250, 420)}>
          Write here and your changes go straight into that repository. Your host builds the page,
          with no server in between.
        </p>
        <div className="as-intro-actions as-lift" style={beat(2500, 380)}>
          <Button variant="primary" onPress={onStart}>
            Get started <Kbd>↵</Kbd>
          </Button>
        </div>
      </div>
      <div className="as-intro-cancel">
        <CancelAction quiet />
      </div>
    </section>
  );
}
