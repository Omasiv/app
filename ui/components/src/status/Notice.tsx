import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Spinner } from "./Spinner";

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
    kind: { info: { color: "$muted" }, warn: { color: "$amber" }, error: { color: "$red" } },
  } as const,
});

export interface NoticeProps {
  kind: "info" | "warn" | "error";
  title: string;
  children?: ReactNode;
  /** Shows a spinner, for work in progress. */
  busy?: boolean;
  /** Buttons after the message; they wrap below it when the notice is narrow. */
  actions?: ReactNode;
}

/** An inline message: info is announced politely, warnings and errors as alerts. */
export function Notice({ kind, title, children, busy, actions }: NoticeProps) {
  return (
    <Frame kind={kind} role={kind === "error" ? "alert" : "status"}>
      {busy && <Spinner />}
      <Body kind={kind}>
        <Text fontWeight="600" color={kind === "info" ? "$text" : undefined}>
          {title}
        </Text>
        {children != null && <> {children}</>}
      </Body>
      {actions != null && <Actions>{actions}</Actions>}
    </Frame>
  );
}
