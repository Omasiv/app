import { useMemo, useState } from "react";
import { Text, View } from "@tamagui/core";
import { RowButton } from "../controls/RowButton";
import { TextField } from "./TextField";

export interface PickItem {
  value: string;
  label: string;
  /** Quiet text at the end of the row (a path, a count). */
  detail?: string;
}

export interface PickListProps {
  /** Names the search field and the list. */
  label: string;
  items: PickItem[];
  value: string;
  onChange(value: string): void;
  disabled?: boolean;
  /** Shown when there are no items at all. */
  empty?: string;
  autoFocus?: boolean;
}

/** A searchable list to choose one item from: type to narrow, press a row to choose it. */
export function PickList({
  label,
  items,
  value,
  onChange,
  disabled,
  empty = "Nothing to choose from.",
  autoFocus,
}: PickListProps) {
  const [q, setQ] = useState("");
  const shown = useMemo(() => {
    const n = q.trim().toLowerCase();
    return n ? items.filter((i) => i.label.toLowerCase().includes(n)) : items;
  }, [items, q]);
  return (
    <View gap="2">
      <TextField
        label={`Search ${label.toLowerCase()}`}
        hideLabel
        type="search"
        placeholder={`Search ${label.toLowerCase()}`}
        value={q}
        onChange={setQ}
        disabled={disabled}
        input={{ autoFocus }}
      />
      <View
        render={<ul aria-label={label} />}
        margin={0}
        padding={0}
        borderTopWidth={1}
        borderBottomWidth={1}
        borderColor="$hair"
        style={{ listStyle: "none", maxHeight: 240, overflowY: "auto" }}
      >
        {shown.map((i, n) => (
          <View key={i.value} render={<li />} borderTopWidth={n ? 1 : 0} borderColor="$hair">
            <RowButton
              columns="minmax(0, 1fr) auto"
              selected={i.value === value}
              pressed={i.value === value}
              disabled={disabled}
              onPress={() => onChange(i.value)}
            >
              <Text fontFamily="body" fontSize="label" fontWeight="600" color="$text">
                {i.label}
              </Text>
              <Text fontFamily="body" fontSize="meta" color="$muted">
                {i.detail}
              </Text>
            </RowButton>
          </View>
        ))}
        {shown.length === 0 && (
          <View render={<li />} padding={14}>
            <Text fontFamily="body" fontSize="label" color="$muted">
              {items.length === 0 ? empty : `No match for “${q}”.`}
            </Text>
          </View>
        )}
      </View>
    </View>
  );
}
