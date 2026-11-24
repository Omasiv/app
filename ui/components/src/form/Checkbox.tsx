import { useId, type ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Help, Label } from "./parts";

const Row = styled(View, {
  name: "Checkbox",
  flexDirection: "row",
  alignItems: "flex-start",
  gap: "2",
  cursor: "pointer",
  variants: { disabled: { true: { opacity: 0.5, cursor: "default" } } } as const,
});

export interface CheckboxProps {
  checked: boolean;
  onChange(checked: boolean): void;
  label: ReactNode;
  /** A line under the label. */
  description?: ReactNode;
  disabled?: boolean;
  /** Names it without a visible label (the label is still read). */
  "aria-label"?: string;
}

/** A native checkbox with its label (and an optional line of help) beside it. */
export function Checkbox({
  checked,
  onChange,
  label,
  description,
  disabled,
  ...rest
}: CheckboxProps) {
  const id = useId();
  return (
    <View gap={2}>
      <Row disabled={disabled} render={<label htmlFor={id} />}>
        <input
          id={id}
          type="checkbox"
          checked={checked}
          disabled={disabled}
          aria-label={rest["aria-label"]}
          aria-describedby={description ? `${id}-d` : undefined}
          onChange={(e) => onChange(e.target.checked)}
          style={{
            width: 16,
            height: 16,
            margin: "2px 0 0",
            flexShrink: 0,
            accentColor: "var(--accent)",
          }}
        />
        <Label>{label}</Label>
      </Row>
      {description && (
        <Help id={`${id}-d`} paddingLeft={24}>
          {description}
        </Help>
      )}
    </View>
  );
}
