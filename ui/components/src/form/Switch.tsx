import { useId, type ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Label } from "./parts";

const Track = styled(View, {
  name: "Switch",
  width: 30,
  height: 18,
  minWidth: 30,
  minHeight: 18,
  maxHeight: 18,
  borderRadius: 9,
  overflow: "hidden",
  // The thumb is placed, not flowed: its position does not depend on the button's own box model.
  position: "relative",
  backgroundColor: "$line",
  cursor: "pointer",
  borderWidth: 0,
  variants: {
    on: { true: { backgroundColor: "$accent" } },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
  } as const,
});

const Thumb = styled(View, {
  name: "SwitchThumb",
  position: "absolute",
  top: 2,
  left: 2,
  width: 14,
  height: 14,
  borderRadius: 7,
  backgroundColor: "$panel",
  variants: { on: { true: { left: 14 } } } as const,
});

export interface SwitchProps {
  checked: boolean;
  onChange(checked: boolean): void;
  /** The switch's accessible name (and its visible label, unless hidden or `visible` is given). */
  label: ReactNode;
  /** Keep the label for screen readers only. */
  hideLabel?: boolean;
  /**
   * Visible text beside the switch, when it reads differently from `label` (which then only names
   * the switch). Clicking it toggles, like the label.
   */
  visible?: ReactNode;
  disabled?: boolean;
}

/** An on/off switch (role="switch") with its label. Clicking the label toggles it. */
export function Switch({ checked, onChange, label, hideLabel, visible, disabled }: SwitchProps) {
  const id = useId();
  const name = typeof label === "string" ? label : undefined;
  const text = visible ?? (hideLabel ? undefined : label);
  return (
    <View flexDirection="row" alignItems="center" gap="2" render={<label htmlFor={id} />}>
      <Track
        on={checked}
        disabled={disabled}
        render={
          <button
            id={id}
            type="button"
            role="switch"
            aria-checked={checked}
            aria-label={name}
            disabled={disabled}
          />
        }
        onPress={disabled ? undefined : () => onChange(!checked)}
      >
        <Thumb on={checked} />
      </Track>
      {text !== undefined && <Label fontWeight="400">{text}</Label>}
    </View>
  );
}
