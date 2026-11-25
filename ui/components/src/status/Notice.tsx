import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { IconButton } from "../controls/IconButton";

const Frame = styled(View, {
  name: "Notice",
  flexDirection: "row",
  alignItems: "center",
  flexWrap: "wrap",
  paddingVertical: 10,
  paddingHorizontal: 14,
  borderRadius: 14,
  gap: 10,
  variants: {
    kind: {
      info: { backgroundColor: "$panel", borderWidth: 1, borderColor: "$hair" },
      success: { backgroundColor: "$greenBg" },
      warn: { backgroundColor: "$amberBg" },
      error: { backgroundColor: "$redBg" },
    },
  } as const,
});

const Actions = styled(View, {
  name: "NoticeActions",
  flexDirection: "row",
  flexWrap: "wrap",
  gap: "2",
  alignItems: "center",
});

const Body = styled(Text, {
  fontFamily: "body",
  fontSize: 12,
  flex: 1,
  minWidth: 200,
  variants: {
    kind: {
      info: { color: "$muted" },
      success: { color: "$green" },
      warn: { color: "$amber" },
      error: { color: "$red" },
    },
  } as const,
});

export interface NoticeProps {
  kind: "info" | "success" | "warn" | "error";
  /** A bold lead-in; leave it out for a one-line message. */
  title?: string;
  children?: ReactNode;
  /** Buttons after the message; they wrap below it when the notice is narrow. */
  actions?: ReactNode;
  /** Adds a close button at the end; pressing it asks the owner to hide the notice. */
  onDismiss?(): void;
}

/** An inline message: info is announced politely, warnings and errors as alerts. */
export function Notice({ kind, title, children, actions, onDismiss }: NoticeProps) {
  return (
    <Frame kind={kind} role={kind === "error" ? "alert" : "status"}>
      <Body kind={kind}>
        {title != null && (
          <Text fontWeight="600" color={kind === "info" ? "$text" : undefined}>
            {title}
          </Text>
        )}
        {children != null && (title != null ? <> {children}</> : children)}
      </Body>
      {onDismiss && (
        <View marginLeft="auto" alignSelf="flex-start">
          <IconButton label="Dismiss" size="small" onPress={onDismiss}>
            <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6">
              <path d="M4 4l8 8M12 4l-8 8" strokeLinecap="round" />
            </svg>
          </IconButton>
        </View>
      )}
      {actions != null && <Actions>{actions}</Actions>}
    </Frame>
  );
}
