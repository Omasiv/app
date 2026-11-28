import type { MouseEvent } from "react";
import { SearchIcon } from "../icons";

export interface CommandPaletteButtonProps {
  /** Visible label (hidden at narrow widths via CSS). */
  label: string;
  /** Accessible name (defaults to `label`). */
  ariaLabel?: string;
  /** Shortcut hint shown at the right, e.g. "⌘K". */
  shortcut?: string;
  onPress(): void;
  /** Additional CSS class names placed on the outer button. */
  className?: string;
}

/**
 * The header's command-palette entry point: a glass-pill button with a search
 * icon, a label and an optional keyboard shortcut hint.
 *
 * Renders as a plain `<button>` so that the shell's `.pr-search` CSS rules
 * (backdrop-filter, border-radius, responsive collapse) take effect directly.
 * Do NOT wrap this in `<Pill>` or `<RowButton>` at the call site.
 */
export function CommandPaletteButton({
  label,
  ariaLabel,
  shortcut,
  onPress,
  className,
}: CommandPaletteButtonProps) {
  function handleClick(e: MouseEvent<HTMLButtonElement>) {
    e.preventDefault();
    onPress();
  }

  return (
    <button
      type="button"
      className={className}
      title={shortcut ? `${label} (${shortcut})` : label}
      aria-label={ariaLabel ?? label}
      onClick={handleClick}
    >
      <SearchIcon size={14} />
      <span>{label}</span>
      {shortcut && <kbd aria-hidden="true">{shortcut}</kbd>}
    </button>
  );
}
