import { useState } from "react";
import { Button } from "../controls/Button";
import { Field } from "./Field";
import { acceleratorFromKeys } from "./shortcut";

/**
 * Records a keyboard shortcut for a setting (ADR 0076). Press "Record", then the keys: a key with a
 * modifier is passed to onRecord as a shell accelerator, such as "Cmd+Shift+N". Escape cancels.
 * Keys are read only while recording, from the field that takes them.
 */
export function ShortcutField({
  label,
  help,
  value,
  disabled = false,
  onRecord,
  onClear,
}: {
  label: string;
  help?: string;
  /** The shortcut now, or "" when none is set. */
  value: string;
  disabled?: boolean;
  onRecord(accelerator: string): void | Promise<void>;
  /** Shown as a Clear button when there is a value and this is given. */
  onClear?(): void | Promise<void>;
}) {
  const [recording, setRecording] = useState(false);
  return (
    <Field
      label={label}
      help={help}
      action={
        <Button disabled={disabled} onPress={() => setRecording(true)}>
          {recording ? "Press a shortcut… (Esc cancels)" : "Record shortcut"}
        </Button>
      }
    >
      <p>
        <span aria-label={`${label} key`}>{value || "No shortcut set"}</span>
        {value && onClear && (
          <>
            {" "}
            <Button disabled={disabled} onPress={() => void onClear()}>
              Clear
            </Button>
          </>
        )}
      </p>
      {recording && (
        <input
          aria-label="Shortcut recorder"
          readOnly
          autoFocus
          value=""
          onKeyDown={(event) => {
            event.preventDefault();
            if (event.key === "Escape") {
              setRecording(false);
              return;
            }
            const accelerator = acceleratorFromKeys({
              code: event.code,
              key: event.key,
              metaKey: event.metaKey,
              ctrlKey: event.ctrlKey,
              altKey: event.altKey,
              shiftKey: event.shiftKey,
            });
            if (!accelerator) return;
            setRecording(false);
            void onRecord(accelerator);
          }}
          onBlur={() => setRecording(false)}
        />
      )}
    </Field>
  );
}
