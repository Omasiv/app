import { styled, View } from "@tamagui/core";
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

export interface SearchPillProps {
  /** Accessible name. */
  label: string;
  value: string;
  onChange(value: string): void;
  placeholder?: string;
  shortcut?: string;
}

/** A pill-shaped search box with an optional shortcut hint. */
export function SearchPill({ label, value, onChange, placeholder, shortcut }: SearchPillProps) {
  return (
    <Frame>
      <Input
        aria-label={label}
        render={
          <input
            type="search"
            value={value}
            placeholder={placeholder ?? label}
            onChange={(e) => onChange(e.target.value)}
          />
        }
      />
      {shortcut && <Kbd>{shortcut}</Kbd>}
    </Frame>
  );
}
