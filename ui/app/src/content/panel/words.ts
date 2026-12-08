import type { CheckState } from "./ChecklistPanel";

/** The badge each checklist state shows: its colour and its word. */
export const CHECK_BADGE: Record<
  CheckState,
  { state: "published" | "warn" | "neutral"; text: string }
> = {
  ok: { state: "published", text: "OK" },
  warn: { state: "warn", text: "To fix" },
  pending: { state: "neutral", text: "Checking" },
};
