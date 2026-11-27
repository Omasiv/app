import { useId, useState, type KeyboardEvent } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Help, Label } from "./parts";

const Field = styled(View, {
  name: "TagInput",
  flexDirection: "row",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "1",
  minHeight: 30,
  paddingHorizontal: "2",
  paddingVertical: "1",
  borderRadius: 8,
  backgroundColor: "$sunk",
  borderWidth: 1,
  borderColor: "$hair",
  width: "100%",
});

const Tag = styled(View, {
  name: "TagInputTag",
  flexDirection: "row",
  alignItems: "center",
  gap: "1",
  height: 22,
  paddingLeft: "2",
  paddingRight: "1",
  borderRadius: "round",
  borderWidth: 1,
  borderColor: "$hair",
  backgroundColor: "$panel",
});

export interface TagInputProps {
  label: string;
  /** The tags now. */
  value: string[];
  onChange(value: string[]): void;
  help?: string;
  placeholder?: string;
  /** Keep the label for screen readers only. */
  hideLabel?: boolean;
}

/**
 * A field of removable tags. Enter or a comma adds what is typed; leaving the field adds it too,
 * so nothing typed is lost. Backspace in an empty field removes the last tag.
 */
export function TagInput({ label, value, onChange, help, placeholder, hideLabel }: TagInputProps) {
  const id = useId();
  const [draft, setDraft] = useState("");
  const commit = (text: string) => {
    const tags = text
      .split(",")
      .map((t) => t.trim())
      .filter((t) => t && !value.includes(t));
    if (tags.length) onChange([...value, ...tags]);
    setDraft("");
  };
  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" || e.key === ",") {
      // Enter with nothing typed is left alone, so a form can still submit.
      if (e.key === "Enter" && !draft.trim()) return;
      e.preventDefault();
      commit(draft);
    } else if (e.key === "Backspace" && draft === "" && value.length > 0) {
      onChange(value.slice(0, -1));
    }
  };
  return (
    <View gap="1" width="100%">
      <Label
        render={<label htmlFor={id} />}
        style={
          hideLabel ? { position: "absolute", width: 1, height: 1, overflow: "hidden" } : undefined
        }
      >
        {label}
      </Label>
      <Field render={<div role="group" aria-label={`${label}, added`} />}>
        {value.map((t) => (
          <Tag key={t}>
            <Text fontFamily="body" fontSize="label" color="$text">
              {t}
            </Text>
            <View
              render={<button type="button" aria-label={`Remove ${t}`} />}
              width={16}
              height={16}
              alignItems="center"
              justifyContent="center"
              borderRadius="round"
              cursor="pointer"
              color="$muted"
              onPress={() => onChange(value.filter((x) => x !== t))}
            >
              <svg
                viewBox="0 0 16 16"
                width="10"
                height="10"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                aria-hidden="true"
              >
                <path d="m4 4 8 8M12 4l-8 8" />
              </svg>
            </View>
          </Tag>
        ))}
        <View
          flex={1}
          minWidth={80}
          render={
            <input
              id={id}
              type="text"
              value={draft}
              placeholder={value.length ? undefined : placeholder}
              aria-describedby={help ? `${id}-h` : undefined}
              onChange={(e) => {
                const v = e.target.value;
                // A pasted list is split at once; a lone comma is handled by the key.
                if (v.includes(",")) commit(v);
                else setDraft(v);
              }}
              onKeyDown={onKeyDown}
              onBlur={() => commit(draft)}
            />
          }
          backgroundColor="transparent"
          borderWidth={0}
          color="$text"
          fontFamily="body"
          fontSize="body"
          outlineWidth={0}
          height={24}
        />
      </Field>
      {help && <Help id={`${id}-h`}>{help}</Help>}
    </View>
  );
}
