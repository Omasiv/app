import type { NotificationKind } from "@omasiv/bridge";

/** What may notify, with the words both Settings and onboarding show. */
export const NOTIFICATION_KINDS: { kind: NotificationKind; label: string; help: string }[] = [
  {
    kind: "update",
    label: "Update ready",
    help: "When a new version is downloaded and ready to restart into.",
  },
  {
    kind: "crosspost",
    label: "Cross-post finished",
    help: "When a cross-post run ends, with how many posts went up and how many failed.",
  },
  {
    kind: "sync",
    label: "Sync failed",
    help: "When a site starts failing to sync. Being offline is not reported.",
  },
];
