import type { Ref } from "react";

export interface FilePickerProps {
  /** The accessible name of the (hidden) file input. */
  label: string;
  /** Called with the files chosen; not called when the dialog is cancelled. */
  onFiles(files: File[]): void;
  accept?: string;
  multiple?: boolean;
  /** Reaches the input: a Button or menu item calls `.click()` on it to open the dialog. */
  inputRef?: Ref<HTMLInputElement>;
}

/**
 * The system file dialog, opened from a button or menu item of your own. The input is hidden;
 * its value is cleared after each choice, so picking the same file again still fires.
 */
export function FilePicker({ label, onFiles, accept, multiple, inputRef }: FilePickerProps) {
  return (
    <input
      ref={inputRef}
      type="file"
      hidden
      aria-label={label}
      accept={accept}
      multiple={multiple}
      onChange={(e) => {
        const files = [...(e.target.files ?? [])];
        e.target.value = "";
        if (files.length > 0) onFiles(files);
      }}
    />
  );
}
