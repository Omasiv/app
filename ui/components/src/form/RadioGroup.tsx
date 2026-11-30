import { useId, type ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Help, Label } from "./parts";

const Option = styled(View, {
  name: "RadioOption",
  flexDirection: "row",
  alignItems: "flex-start",
  gap: "2",
  cursor: "pointer",
  variants: { disabled: { true: { opacity: 0.5, cursor: "default" } } } as const,
});

export interface RadioOption<T extends string> {
  value: T;
  label: ReactNode;
  /** A line under the label, read with the option. */
  description?: ReactNode;
  disabled?: boolean;
}

export interface RadioGroupProps<T extends string> {
  /** Names the group for screen readers. The group draws no label of its own: put one beside it. */
  label: string;
  value: T;
  onChange(value: T): void;
  options: RadioOption<T>[];
  disabled?: boolean;
}

/**
 * One choice from a short list, as native radio buttons (arrow keys move between them). Each
 * option is a label with an optional line of description. Use it inside a Field or a Panel row.
 */
export function RadioGroup<T extends string>({
  label,
  value,
  onChange,
  options,
  disabled,
}: RadioGroupProps<T>) {
  const name = useId();
  return (
    <View role="radiogroup" aria-label={label} gap="1">
      {options.map((o, i) => {
        const off = disabled || o.disabled;
        // The label names the radio; the description is outside it, so it is read as a description.
        const id = `${name}-${i}`;
        return (
          <Option key={o.value} disabled={!!off}>
            <input
              id={id}
              type="radio"
              name={name}
              value={o.value}
              checked={value === o.value}
              disabled={off}
              aria-describedby={o.description ? `${id}-d` : undefined}
              onChange={() => onChange(o.value)}
              style={{
                width: 16,
                height: 16,
                margin: "2px 0 0",
                flexShrink: 0,
                accentColor: "var(--accent)",
              }}
            />
            <View gap="1" flex={1} minWidth={0}>
              {/* A 20px line, so the circle (2px down, 16px tall) sits on the middle of it. */}
              <View minHeight={20} justifyContent="center">
                <Label fontWeight="400" render={<label htmlFor={id} />}>
                  {o.label}
                </Label>
              </View>
              {o.description && <Help id={`${id}-d`}>{o.description}</Help>}
            </View>
          </Option>
        );
      })}
    </View>
  );
}
