import { useEffect, useRef, useState } from "react";
import { styled, View, type TamaguiElement } from "@tamagui/core";
import { Button } from "../controls/Button";
import { IconButton } from "../controls/IconButton";
import { Kbd } from "../controls/Kbd";
import { CloseIcon } from "../icons/icons";
import { Field } from "./Field";
import { acceleratorFromKeys, heldKeycaps, keycapsFor, type KeyPress } from "./shortcut";

const Row = styled(View, {
  name: "ShortcutRow",
  flexDirection: "row",
  alignItems: "center",
  gap: 6,
});

const Well = styled(View, {
  name: "ShortcutWell",
  flexDirection: "row",
  alignItems: "center",
  gap: 6,
  minHeight: 32,
  minWidth: 180,
  paddingHorizontal: 10,
  borderRadius: 8,
  borderWidth: 1,
  borderColor: "$accent",
});

/** The keycaps of a shortcut, grouped so a reader or a test can name the whole of it. */
function Keycaps({ keys, label }: { keys: string[]; label: string }) {
  return (
    <Row role="group" aria-label={label}>
      {keys.map((k, i) => (
        <Kbd key={i} cap aria-hidden>
          {k}
        </Kbd>
      ))}
    </Row>
  );
}

function pressOf(event: {
  code: string;
  key: string;
  metaKey: boolean;
  ctrlKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
}): KeyPress {
  return {
    code: event.code,
    key: event.key,
    metaKey: event.metaKey,
    ctrlKey: event.ctrlKey,
    altKey: event.altKey,
    shiftKey: event.shiftKey,
  };
}

/**
 * Records a keyboard shortcut for a setting (ADR 0076). A saved shortcut shows as keycaps, which
 * press again to record a new one, with an X beside them to clear it. While recording, the keys
 * held show at once; a key with a modifier is passed to onRecord as a shell accelerator, such as
 * "Cmd+Shift+N". Escape cancels. On a Mac the keys show as ⌃ ⌥ ⇧ ⌘.
 */
export function ShortcutField({
  label,
  help,
  value,
  mac = false,
  disabled = false,
  onRecord,
  onClear,
}: {
  label: string;
  help?: string;
  /** The shortcut now, or "" when none is set. */
  value: string;
  /** Show Mac symbols (⌥ for Alt). */
  mac?: boolean;
  disabled?: boolean;
  onRecord(accelerator: string): void | Promise<void>;
  /** Shown as an X beside the keys when there is a value and this is given. */
  onClear?(): void | Promise<void>;
}) {
  const [recording, setRecording] = useState(false);
  const [held, setHeld] = useState<string[]>([]);
  const well = useRef<TamaguiElement | null>(null);
  useEffect(() => {
    if (recording) (well.current as unknown as HTMLElement | null)?.focus();
  }, [recording]);
  const stop = () => {
    setRecording(false);
    setHeld([]);
  };

  let action;
  if (recording) {
    action = (
      <Well
        ref={well}
        role="group"
        aria-label="Shortcut recorder"
        tabIndex={0}
        onKeyDown={(event: React.KeyboardEvent) => {
          event.preventDefault();
          if (event.key === "Escape") {
            stop();
            return;
          }
          const press = pressOf(event);
          const accelerator = acceleratorFromKeys(press);
          if (!accelerator) {
            setHeld(heldKeycaps(press, mac));
            return;
          }
          stop();
          void onRecord(accelerator);
        }}
        onKeyUp={(event: React.KeyboardEvent) => setHeld(heldKeycaps(pressOf(event), mac))}
        onBlur={stop}
      >
        {held.length > 0 ? (
          <Keycaps keys={held} label="Keys held" />
        ) : (
          <View paddingHorizontal="2.5">Press a shortcut</View>
        )}
      </Well>
    );
  } else if (value) {
    action = (
      <Row>
        <Button
          disabled={disabled}
          aria-label={`Change shortcut ${value}`}
          onPress={() => setRecording(true)}
        >
          <Keycaps keys={keycapsFor(value, mac)} label={value} />
        </Button>
        {onClear && (
          <IconButton
            label="Clear shortcut"
            size="small"
            disabled={disabled}
            onPress={() => void onClear()}
          >
            <CloseIcon />
          </IconButton>
        )}
      </Row>
    );
  } else {
    action = (
      <Button disabled={disabled} onPress={() => setRecording(true)}>
        Record shortcut
      </Button>
    );
  }

  return (
    <Field label={label} help={help} action={action}>
      {!value && !recording && <View paddingHorizontal="2.5">No shortcut set</View>}
    </Field>
  );
}
