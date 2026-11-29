import { Text, View } from "@tamagui/core";

export interface StepBarsProps {
  /** Step names in order. */
  steps: readonly string[];
  /** Index of the current step. */
  at: number;
}

/** One bar per step (done green, current accent) with the current step named: a flow's progress. */
export function StepBars({ steps, at }: StepBarsProps) {
  return (
    <View
      flexDirection="row"
      alignItems="center"
      gap={6}
      role="group"
      aria-label={`Step ${at + 1} of ${steps.length}: ${steps[at]}`}
    >
      {steps.map((n, i) => (
        <View
          key={n}
          data-state={i < at ? "done" : i === at ? "on" : "next"}
          width={22}
          height={4}
          borderRadius={2}
          backgroundColor={i < at ? "$green" : i === at ? "$accent" : "$line"}
        />
      ))}
      <Text fontFamily="body" fontSize={11.5} color="$faint" marginLeft={4}>
        {steps[at]}
      </Text>
    </View>
  );
}
