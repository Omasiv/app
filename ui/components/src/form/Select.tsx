import { useId, type ReactNode } from "react";
import { View } from "@tamagui/core";
import { Label, hidden } from "./parts";

export interface SelectOption {
  value: string;
  label: string;
  disabled?: boolean;
}

export interface SelectProps {
  /** The select's name: shown above it, or read by screen readers with `hideLabel` or `bare`. */
  label: string;
  value: string;
  onChange(value: string): void;
  /** The choices. Or pass `<option>` / `<optgroup>` children for anything richer. */
  options?: SelectOption[];
  children?: ReactNode;
  /** Keep the label for screen readers only (a visible label is drawn elsewhere). */
  hideLabel?: boolean;
  /** Only the control: no label element; `label` becomes its aria-label ("" when a surrounding <label> names it). */
  bare?: boolean;
  disabled?: boolean;
  /** 30px by default, 24px small, or a 34px pill to align with SearchPill. */
  size?: "default" | "small" | "pill";
  /** Fill the width of its container instead of fitting its text. */
  fill?: boolean;
  id?: string;
}

const HEIGHT = { default: 30, small: 24, pill: 34 } as const;

/**
 * The app's one dropdown: a native select (so the platform's menu, keyboard and accessibility come
 * free) drawn to the design: fixed height, text centred in it, our chevron, our colours. The look
 * is set inline so no stylesheet for plain buttons or inputs can bend it.
 */
export function Select({
  label,
  value,
  onChange,
  options,
  children,
  hideLabel,
  bare,
  disabled,
  size = "default",
  fill,
  id,
}: SelectProps) {
  const auto = useId();
  const sid = id ?? auto;
  const h = HEIGHT[size];
  const control = (
    <span
      style={{
        position: "relative",
        display: fill ? "flex" : "inline-flex",
        alignItems: "center",
        width: fill ? "100%" : undefined,
        maxWidth: "100%",
      }}
    >
      <select
        id={sid}
        className="ctl-select"
        aria-label={bare && label ? label : undefined}
        value={value}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
        style={{
          WebkitAppearance: "none",
          appearance: "none",
          boxSizing: "border-box",
          width: fill ? "100%" : undefined,
          minWidth: 0,
          maxWidth: "100%",
          height: h,
          minHeight: h,
          margin: 0,
          padding: `0 ${size === "small" ? 24 : 30}px 0 ${size === "small" ? 8 : 12}px`,
          lineHeight: `${h - 2}px`,
          border: "1px solid var(--hair)",
          borderRadius: size === "small" ? 6 : size === "pill" ? 17 : 8,
          background: "var(--sunk)",
          color: "var(--text)",
          font: "inherit",
          fontSize: size === "small" ? 12 : size === "pill" ? 13 : "inherit",
          opacity: disabled ? 0.5 : 1,
          cursor: disabled ? "default" : "pointer",
          textOverflow: "ellipsis",
        }}
      >
        {options
          ? options.map((o) => (
              <option key={o.value} value={o.value} disabled={o.disabled}>
                {o.label}
              </option>
            ))
          : children}
      </select>
      <svg
        aria-hidden="true"
        viewBox="0 0 10 14"
        width={10}
        height={14}
        fill="none"
        stroke="currentColor"
        strokeWidth={1.5}
        strokeLinecap="round"
        strokeLinejoin="round"
        style={{
          position: "absolute",
          right: size === "small" ? 7 : 10,
          pointerEvents: "none",
          color: "var(--muted)",
        }}
      >
        <path d="M2 5l3-3 3 3M2 9l3 3 3-3" />
      </svg>
    </span>
  );
  if (bare) return control;
  return (
    <View gap="1" alignItems={fill ? "stretch" : "flex-start"}>
      <Label render={<label htmlFor={sid} />} style={hideLabel ? hidden : undefined}>
        {label}
      </Label>
      {control}
    </View>
  );
}
