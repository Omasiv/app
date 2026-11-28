export interface TitleInputProps {
  /** The accessible name (the page draws no label). */
  label: string;
  value: string;
  onChange(value: string): void;
  placeholder?: string;
  readOnly?: boolean;
  disabled?: boolean;
  autoFocus?: boolean;
  /** Marks the title invalid (an error is shown elsewhere). */
  invalid?: boolean;
  onBlur?(): void;
}

/**
 * The page title of a writing surface: a large, borderless line that sits above the body. It
 * shows a caret, not a ring, so it reads as part of the page.
 */
export function TitleInput({
  label,
  value,
  onChange,
  placeholder,
  readOnly,
  disabled,
  autoFocus,
  invalid,
  onBlur,
}: TitleInputProps) {
  return (
    <input
      className="ctl-title"
      data-page-title=""
      aria-label={label}
      aria-invalid={invalid ? true : undefined}
      placeholder={placeholder}
      value={value}
      readOnly={readOnly}
      disabled={disabled}
      autoFocus={autoFocus}
      onBlur={onBlur}
      onChange={(e) => onChange(e.target.value)}
    />
  );
}
