import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Spinner } from "./Spinner";

const Frame = styled(View, {
  name: "Notice",
  flexDirection: "row",
  alignItems: "flex-start",
  gap: "2",
  paddingVertical: 9,
  paddingHorizontal: 10,
  borderRadius: 12,
  variants: {
    kind: {
      info: { backgroundColor: "$blueBg" },
      warn: { backgroundColor: "$amberBg" },
      error: { backgroundColor: "$redBg" },
    },
  } as const,
});

const Body = styled(Text, {
  fontFamily: "body",
  fontSize: 12,
  variants: {
    kind: { info: { color: "$blue" }, warn: { color: "$amber" }, error: { color: "$red" } },
  } as const,
});

export interface NoticeProps {
  kind: "info" | "warn" | "error";
  title: string;
  children?: ReactNode;
  /** Shows a spinner, for work in progress. */
  busy?: boolean;
}

/** An inline message: info is announced politely, warnings and errors as alerts. */
export function Notice({ kind, title, children, busy }: NoticeProps) {
  return (
    <Frame kind={kind} {...({ role: kind === "info" ? "status" : "alert" } as object)}>
      {busy && <Spinner />}
      <Body kind={kind}>
        <Text fontWeight="600">{title}</Text>
        {children != null && <> {children}</>}
      </Body>
    </Frame>
  );
}
