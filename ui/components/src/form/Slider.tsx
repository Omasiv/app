import type { CSSProperties } from "react";

export interface SliderProps {
  /** The accessible name: "Position", "Scale". */
  label: string;
  value: number;
  onChange(value: number): void;
  min?: number;
  max?: number;
  step?: number;
  /** What a screen reader says instead of the bare number ("1:20 of 2:00:00"). */
  valueText?: string;
  disabled?: boolean;
}

/**
 * A line with a handle. The part before the handle is filled with the accent. Native range input,
 * so keyboard (arrows, Home, End, Page keys) and touch work as the system does them.
 */
export function Slider({
  label,
  value,
  onChange,
  min = 0,
  max = 100,
  step = 1,
  valueText,
  disabled,
}: SliderProps) {
  const span = max - min;
  const pct = span > 0 ? Math.min(100, Math.max(0, ((value - min) / span) * 100)) : 0;
  return (
    <input
      type="range"
      className="ctl-slider"
      aria-label={label}
      aria-valuetext={valueText}
      min={min}
      max={max}
      step={step}
      value={value}
      disabled={disabled}
      style={{ "--fill": `${pct}%` } as CSSProperties}
      onChange={(e) => onChange(Number(e.target.value))}
    />
  );
}
