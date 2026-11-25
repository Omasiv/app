import { useId } from "react";
import { View, Theme } from "@tamagui/core";
import type { StateName } from "@pressroom/theme";
import { Badge } from "./Badge";
import { Tooltip } from "../form/Tooltip";

export interface StatusBadgeProps {
  state: StateName | "neutral";
  /** The status in a word or two: "Signed in". */
  children: string;
  /** Said on hover when it has shrunk to a dot (defaults to the label). */
  detail?: string;
}

/**
 * A status that sits right beside a title. While its row has room it is a badge; when the page
 * narrows (`.pr-status-host` in a container query, see settings-flat.css) it becomes a coloured
 * dot that says the same on hover or focus.
 */
export function StatusBadge({ state, children, detail }: StatusBadgeProps) {
  const id = useId();
  const dot = (
    <View
      width={8}
      height={8}
      borderRadius={4}
      backgroundColor={state === "neutral" ? "$faint" : "$color"}
    />
  );
  return (
    <>
      <span className="pr-status-full">
        <Badge state={state}>{children}</Badge>
      </span>
      <span className="pr-status-dot" role="img" aria-label={children} tabIndex={0} data-id={id}>
        <Tooltip content={detail ?? children}>
          {state === "neutral" ? dot : <Theme name={state}>{dot}</Theme>}
        </Tooltip>
      </span>
    </>
  );
}
