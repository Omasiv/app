import { View } from "@tamagui/core";

export interface ProgressProps {
  /** How far along, 0 to 1. */
  value: number;
  /** What it measures, for a screen reader: "Listened". */
  label: string;
  /** Line thickness in px. */
  height?: number;
}

/** A thin line filled to `value`: how much is listened to, uploaded, done. It is not interactive. */
export function Progress({ value, label, height = 2 }: ProgressProps) {
  const v = Math.min(1, Math.max(0, Number.isFinite(value) ? value : 0));
  return (
    <View
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(v * 100)}
      height={height}
      borderRadius={height / 2}
      backgroundColor="$hair"
      overflow="hidden"
      width="100%"
    >
      <View
        height="100%"
        borderRadius={height / 2}
        backgroundColor="$accent"
        style={{ width: `${v * 100}%` }}
      />
    </View>
  );
}
