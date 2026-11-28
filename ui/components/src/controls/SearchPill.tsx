import { styled, View } from "@tamagui/core";
import type { KeyboardEvent, Ref } from "react";
import { IconButton } from "./IconButton";
import { Kbd } from "./Kbd";

const Frame = styled(View, {
  name: "SearchPill",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  height: "pill",
  paddingHorizontal: "3",
  borderRadius: "pill",
  backgroundColor: "$sunk",
  borderWidth: 1,
  borderColor: "$hair",
});

const Input = styled(View, {
  flex: 1,
  minWidth: 0,
  backgroundColor: "transparent",
  borderWidth: 0,
  color: "$text",
  fontFamily: "body",
  fontSize: "body",
  outlineWidth: 0,
});

function SearchIcon() {
  return (
    <View color="$muted" aria-hidden>
      <svg
        viewBox="0 0 16 16"
        width="14"
        height="14"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.5"
      >
        <circle cx="7" cy="7" r="4.5" />
        <path d="m10.5 10.5 3 3" />
      </svg>
    </View>
  );
}

export interface SearchPillProps {
  /** Accessible name. */
  label: string;
  value: string;
  onChange(value: string): void;
  placeholder?: string;
  shortcut?: string;
  /** Reaches the input, to focus it. */
  inputRef?: Ref<HTMLInputElement>;
  onKeyDown?(e: KeyboardEvent<HTMLInputElement>): void;
  /** Shows a Clear button while there is text; it calls this. */
  onClear?(): void;
  /** The Clear button's name, when "Clear search" is not specific enough. */
  clearLabel?: string;
  /** Take focus on mount. */
  autoFocus?: boolean;
}

/** A pill-shaped search box with an optional shortcut hint and Clear button. */
export function SearchPill({
  label,
  value,
  onChange,
  placeholder,
  shortcut,
  inputRef,
  onKeyDown,
  onClear,
  clearLabel = "Clear search",
  autoFocus,
}: SearchPillProps) {
  return (
    <Frame data-search-pill="">
      <SearchIcon />
      <Input
        aria-label={label}
        render={
          <input
            type="search"
            ref={inputRef}
            onKeyDown={onKeyDown}
            value={value}
            autoFocus={autoFocus}
            placeholder={placeholder ?? label}
            onChange={(e) => onChange(e.target.value)}
          />
        }
      />
      {onClear && value && (
        <IconButton label={clearLabel} size="small" onPress={onClear}>
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.5">
            <path d="m4 4 8 8M12 4l-8 8" />
          </svg>
        </IconButton>
      )}
      {shortcut && <Kbd>{shortcut}</Kbd>}
    </Frame>
  );
}
