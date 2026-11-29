import type { ComponentType } from "react";
import { AnimatePresence, motion } from "motion/react";
import { BEATS, FOUND_LOCAL_CAPTION, beatForStep, type BeatId } from "./beats";
import type { BeatProps } from "./BeatSvg";
import { useSceneMotion } from "./useSceneMotion";
import { AddingBeat } from "./beats/AddingBeat";
import { FoundBeat } from "./beats/FoundBeat";
import { LocalBeat } from "./beats/LocalBeat";
import { RepositoryBeat } from "./beats/RepositoryBeat";
import { SetupBeat } from "./beats/SetupBeat";
import { SignInBeat } from "./beats/SignInBeat";

const BEAT_COMPONENTS: Record<BeatId, ComponentType<BeatProps>> = {
  signin: SignInBeat,
  repository: RepositoryBeat,
  setup: SetupBeat,
  adding: AddingBeat,
  found: FoundBeat,
  local: LocalBeat,
};

const FADE_SECONDS = 0.3;

interface StepMapProps {
  step: string;
  variant: "side" | "strip";
  still?: boolean;
  /** The add-site choice was a local folder: the found beat says nothing syncs. */
  local?: boolean;
}

// The pinned picture of the current add-site step: its beat, with the caption as visible text.
// A step change cross-fades the beat; with motion off (or `still`) the swap is instant.
export function StepMap({ step, variant, still, local }: StepMapProps) {
  const motionOk = useSceneMotion().animate;
  const id = beatForStep(step);
  if (id === null) return null;

  const Beat = BEAT_COMPONENTS[id];
  const caption = local && id === "found" ? FOUND_LOCAL_CAPTION : BEATS[id].caption;
  const frame = (
    <>
      <Beat still={still} local={local} />
      <p className="sc-caption">{caption}</p>
    </>
  );

  return (
    <aside className="sc-map" data-variant={variant} data-beat={id}>
      {motionOk && !still ? (
        <div className="sc-map-stage">
          {/* No `initial={false}` here: Motion hands it down to every motion element below, which
              would block each beat's own loop from ever starting. */}
          <AnimatePresence mode="popLayout">
            <motion.div
              key={id}
              className="sc-map-frame"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: FADE_SECONDS }}
            >
              {frame}
            </motion.div>
          </AnimatePresence>
        </div>
      ) : (
        <div key={id} className="sc-map-frame">
          {frame}
        </div>
      )}
    </aside>
  );
}
