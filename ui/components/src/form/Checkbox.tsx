import { useId, type MouseEvent, type ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Help, Label } from "./parts";

const Row = styled(View, {
  name: "Checkbox",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  minHeight: 24,
  cursor: "pointer",
  variants: { disabled: { true: { opacity: 0.5, cursor: "default" } } } as const,
});

export interface CheckboxProps {
  checked: boolean;
  onChange(checked: boolean): void;
  /** `null` shows the box alone (no empty label or gap): give it an `aria-label` then. */
  label: ReactNode;
  /** A line under the label. */
  description?: ReactNode;
  disabled?: boolean;
  /**
   * A sample between the box and the label (a glyph, a line): centred in a fixed-width slot, so
   * a list of rows lines up. Decorative; the label names the box.
   */
  sample?: ReactNode;
  /** Names it without a visible label (the label is still read). */
  "aria-label"?: string;
  /** The click itself, e.g. to read shift for a range selection. */
  onClick?(e: MouseEvent<HTMLInputElement>): void;
  ariaDisabled?: boolean;
}

/** A native checkbox with its label (and an optional line of help) beside it. */
export function Checkbox({
  checked,
  onChange,
  label,
  description,
  disabled,
  sample,
  onClick,
  ariaDisabled,
  ...rest
}: CheckboxProps) {
  const id = useId();
  return (
    <View gap={0.5}>
      <Row disabled={disabled} render={<label htmlFor={id} />}>
        <input
          id={id}
          type="checkbox"
          checked={checked}
          disabled={disabled}
          aria-disabled={ariaDisabled}
          aria-label={rest["aria-label"]}
          aria-describedby={description ? `${id}-d` : undefined}
          onChange={(e) => onChange(e.target.checked)}
          onClick={onClick}
          style={{
            width: 16,
            height: 16,
            margin: 0,
            flexShrink: 0,
            accentColor: "var(--accent)",
          }}
        />
        {sample !== undefined && (
          <View width={32} flexShrink={0} alignItems="center" justifyContent="center" aria-hidden>
            {sample}
          </View>
        )}
        {label != null && label !== false && label !== "" && (
          <Label fontWeight="400" paddingHorizontal={0}>
            {label}
          </Label>
        )}
      </Row>
      {description && (
        // Under the label's text: box (16) + gap (8), plus the sample slot (32) and its gap (8).
        <Help id={`${id}-d`} paddingLeft={sample !== undefined ? 64 : 24} paddingRight={0}>
          {description}
        </Help>
      )}
    </View>
  );
}
