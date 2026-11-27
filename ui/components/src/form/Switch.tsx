import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Label } from "./parts";

const Track = styled(View, {
  name: "Switch",
  width: 30,
  height: 18,
  borderRadius: 9,
  padding: 2,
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
  width: 14,
  height: 14,
  borderRadius: 7,
  backgroundColor: "$panel",
  variants: { on: { true: { transform: [{ translateX: 12 }] } } } as const,
});

export interface SwitchProps {
  checked: boolean;
  onChange(checked: boolean): void;
  label: ReactNode;
  /** Keep the label for screen readers only. */
  hideLabel?: boolean;
  disabled?: boolean;
}

/** An on/off switch (role="switch") with its label. */
export function Switch({ checked, onChange, label, hideLabel, disabled }: SwitchProps) {
  const name = typeof label === "string" ? label : undefined;
  return (
    <View flexDirection="row" alignItems="center" gap="2">
      <Track
        on={checked}
        disabled={disabled}
        render={
          <button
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
      {!hideLabel && <Label fontWeight="400">{label}</Label>}
    </View>
  );
}
