import { StepBars } from "@pressroom/components";

export const STEP_NAMES = ["Sign in", "Repository", "Set up", "Add"] as const;

/** Four bars, the way through filled in, with the current step named: the sheet's progress. */
export function StepDots({ at }: { at: number }) {
  return <StepBars steps={STEP_NAMES} at={at} />;
}
