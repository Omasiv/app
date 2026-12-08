import { useId, type ReactNode } from "react";
import { Text, View } from "@tamagui/core";

export interface SectionProps {
  title: string;
  description?: ReactNode;
  children?: ReactNode;
  /** No side inset on the heading: for a section whose content isn't in card rows (a dialog step). */
  flush?: boolean;
  /** A control at the heading row's end, e.g. a page's add button. */
  action?: ReactNode;
}

/** A titled group on a page (a region named by its heading), e.g. one block of settings. */
export function Section({ title, description, children, flush, action }: SectionProps) {
  const id = useId();
  return (
    <View render={<section aria-labelledby={id} />} gap="2" marginBottom="5">
      {/* Inset like a card's rows (14px), so the heading lines up with the text, not the border. */}
      <View flexDirection="row" alignItems="flex-start" gap="2" paddingHorizontal={flush ? 0 : 14}>
        <View gap="1" flex={1} minWidth={0}>
          <Text
            id={id}
            render={<h3 />}
            fontFamily="body"
            fontSize={13}
            fontWeight="600"
            color="$text"
            margin={0}
          >
            {title}
          </Text>
          {description != null && (
            <Text fontFamily="body" fontSize={12} color="$muted">
              {description}
            </Text>
          )}
        </View>
        {action}
      </View>
      {children}
    </View>
  );
}
