import { useId, useState, type ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Label } from "../form/parts";
import { ChevronRightIcon } from "../icons";

const Root = styled(View, {
  name: "Disclosure",
  variants: {
    framed: {
      true: {
        borderWidth: 1,
        borderColor: "$hair",
        borderRadius: 14,
        overflow: "hidden",
      },
    },
  } as const,
});

// Framed, the summary loses the button chrome (its border, fill and round corners) so it reads as
// the box's own header line rather than a pill inside it.
const Toggle = styled(View, {
  name: "DisclosureToggle",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  minHeight: 28,
  cursor: "pointer",
  outlineWidth: 0,
  paddingVertical: "1",
  variants: {
    framed: {
      true: {
        borderWidth: 0,
        borderRadius: 0,
        backgroundColor: "transparent",
        paddingHorizontal: "3",
        paddingVertical: "2",
        minHeight: 34,
      },
    },
  } as const,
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
  /**
   * One hairline box around the summary and the section, so the contents read as part of the
   * summary. Without it the summary keeps the plain button look.
   */
  framed?: boolean;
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
  framed = false,
  onOpenChange,
  children,
}: DisclosureProps) {
  const id = useId();
  const [own, setOwn] = useState(defaultOpen);
  const isOpen = open ?? own;
  const regionId = `${id}-region`;
  return (
    <Root framed={framed}>
      <Toggle
        framed={framed}
        render={<button type="button" aria-expanded={isOpen} aria-controls={regionId} />}
        onPress={() => {
          if (open === undefined) setOwn(!isOpen);
          onOpenChange?.(!isOpen);
        }}
      >
        <Chevron open={isOpen}>
          <ChevronRightIcon size={14} strokeWidth={2} />
        </Chevron>
        <Label>{summary}</Label>
      </Toggle>
      <View
        id={regionId}
        display={isOpen ? "flex" : "none"}
        paddingTop="2"
        paddingLeft={framed ? 0 : 14}
        paddingBottom={framed && isOpen ? "2" : undefined}
      >
        {children}
      </View>
    </Root>
  );
}
