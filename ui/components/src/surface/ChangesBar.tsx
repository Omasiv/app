import { useId, useState } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Button } from "../controls/Button";
import { ChevronDownIcon, ChevronUpIcon } from "../icons";

const Bar = styled(View, {
  name: "ChangesBar",
  // A floating layer: it stays in reach at the foot of the page while there is something to save.
  position: "sticky" as "absolute",
  bottom: 16,
  zIndex: 20,
  alignSelf: "center",
  width: "100%",
  maxWidth: 560,
  backgroundColor: "$panel",
  borderRadius: 14,
  borderWidth: 1,
  borderColor: "$hair",
  boxShadow: "var(--float)",
  overflow: "hidden",
});

export interface ChangesBarProps {
  /** One line naming what is pending, e.g. "2 changes to save". */
  summary: string;
  /** The changes, one line each. The bar expands to show them; leave it out for a summary only. */
  changes?: string[];
  busy?: boolean;
  onSave(): void;
  /** Leave it out when the changes cannot be thrown away from here. */
  onDiscard?(): void;
}

/** The floating bar for pending changes: a summary that expands to the list, and Save and Discard. */
export function ChangesBar({ summary, changes, busy, onSave, onDiscard }: ChangesBarProps) {
  const [open, setOpen] = useState(false);
  const listId = useId();
  const expandable = !!changes?.length;
  return (
    <Bar role="region" aria-label="Unsaved changes">
      {open && changes && changes.length > 0 && (
        <View
          id={listId}
          paddingHorizontal="4"
          paddingTop="3"
          gap="1"
          maxHeight={240}
          overflow="scroll"
        >
          {changes.map((line, i) => (
            <Text key={i} fontSize={12} color="$muted">
              {line}
            </Text>
          ))}
        </View>
      )}
      <View
        flexDirection="row"
        alignItems="center"
        gap="2"
        paddingHorizontal="3"
        paddingVertical="2"
      >
        {expandable ? (
          <Button
            variant="ghost"
            size="small"
            aria-expanded={open}
            aria-controls={listId}
            icon={open ? <ChevronDownIcon size={14} /> : <ChevronUpIcon size={14} />}
            onPress={() => setOpen(!open)}
          >
            {summary}
          </Button>
        ) : (
          <Text fontSize={12} color="$muted" flex={1}>
            {summary}
          </Text>
        )}
        <View flex={1} />
        {onDiscard && (
          <Button variant="ghost" size="small" disabled={busy} onPress={onDiscard}>
            Discard changes
          </Button>
        )}
        <Button variant="primary" size="small" disabled={busy} onPress={onSave}>
          {busy ? "Saving…" : "Save changes"}
        </Button>
      </View>
    </Bar>
  );
}
