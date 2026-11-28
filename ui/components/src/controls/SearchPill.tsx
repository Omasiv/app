import { styled, View } from "@tamagui/core";
import type { KeyboardEvent, Ref } from "react";
import { CloseIcon, SearchIcon } from "../icons";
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

function SearchGlyph() {
  return (
    <View color="$muted" aria-hidden>
      <SearchIcon size={14} />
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
  /** Escape is claimed only when the action doesn't return false. */
  onEscape?(): boolean | void;
  /** Enter confirms the search or jumps to a result. */
  onSubmit?(): boolean | void;
  blurOnEscape?: boolean;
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
  onEscape,
  onSubmit,
  blurOnEscape,
}: SearchPillProps) {
  return (
    <Frame data-search-pill="">
      <SearchGlyph />
      <Input
        aria-label={label}
        render={
          <input
            type="search"
            ref={inputRef}
            onKeyDown={(event) => {
              onKeyDown?.(event);
              if (event.defaultPrevented || event.nativeEvent.isComposing) return;
              const action =
                event.key === "Escape" ? onEscape : event.key === "Enter" ? onSubmit : undefined;
              if (!action || action() === false) return;
              event.preventDefault();
              event.stopPropagation();
              if (event.key === "Escape" && blurOnEscape) event.currentTarget.blur();
            }}
            value={value}
            autoFocus={autoFocus}
            placeholder={placeholder ?? label}
            onChange={(e) => onChange(e.target.value)}
          />
        }
      />
      {onClear && value && (
        <IconButton label={clearLabel} size="small" onPress={onClear}>
          <CloseIcon />
        </IconButton>
      )}
      {shortcut && <Kbd>{shortcut}</Kbd>}
    </Frame>
  );
}
