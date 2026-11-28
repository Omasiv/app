import { useId, useState, type ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Label } from "../form/parts";

const Toggle = styled(View, {
  name: "DisclosureToggle",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  minHeight: 28,
  cursor: "pointer",
  outlineWidth: 0,
  paddingVertical: "1",
});

const Chevron = styled(View, {
  name: "DisclosureChevron",
  width: 14,
  height: 14,
  alignItems: "center",
  justifyContent: "center",
  flexShrink: 0,
  variants: {
    open: { true: { transform: [{ rotate: "90deg" }] } },
  } as const,
});

export interface DisclosureProps {
  /** The line that opens and closes the section: text, or a node for a richer line. */
  summary: ReactNode;
  /** Controlled open state. Leave it out to let the disclosure keep its own. */
  open?: boolean;
  /** The starting state when uncontrolled. */
  defaultOpen?: boolean;
  onOpenChange?(open: boolean): void;
  children?: ReactNode;
}

/**
 * A section that opens and closes from its summary line. The summary is a button with
 * aria-expanded, and it controls the region below it, so Enter and Space work as they do on any
 * button. Closed, the region is hidden but its content stays mounted.
 */
export function Disclosure({
  summary,
  open,
  defaultOpen = false,
  onOpenChange,
  children,
}: DisclosureProps) {
  const id = useId();
  const [own, setOwn] = useState(defaultOpen);
  const isOpen = open ?? own;
  const regionId = `${id}-region`;
  return (
    <View>
      <Toggle
        render={<button type="button" aria-expanded={isOpen} aria-controls={regionId} />}
        onPress={() => {
          if (open === undefined) setOwn(!isOpen);
          onOpenChange?.(!isOpen);
        }}
      >
        <Chevron open={isOpen}>
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            aria-hidden="true"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M9 6l6 6-6 6" />
          </svg>
        </Chevron>
        <Label>{summary}</Label>
      </Toggle>
      <View id={regionId} display={isOpen ? "flex" : "none"} paddingTop="2" paddingLeft={14}>
        {children}
      </View>
    </View>
  );
}
