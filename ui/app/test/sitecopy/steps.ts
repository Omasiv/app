import type { UserEvent } from "@testing-library/user-event";
import { within } from "@testing-library/react";

const DESTINATION = "Where should this copy go?";
const FIELDS = "Review the fields";
const REVIEW = "Media and final review";
const SITE_NAMES: Record<string, RegExp> = { site2: /^Other/, site3: /^Third/ };
const COLLECTION_LABELS: Record<string, string> = { posts: "Posts", pages: "pages" };

const on = (dialog: HTMLElement, heading: string) =>
  within(dialog).queryByRole("heading", { name: heading });

export async function toFields(user: UserEvent, dialog: HTMLElement): Promise<void> {
  if (on(dialog, DESTINATION)) {
    await user.click(within(dialog).getByRole("button", { name: "Next" }));
  } else if (!on(dialog, FIELDS)) {
    await user.click(within(dialog).getByRole("button", { name: "Back" }));
  }
  await within(dialog).findByRole("heading", { name: FIELDS });
}

export async function toReview(user: UserEvent, dialog: HTMLElement): Promise<void> {
  if (on(dialog, DESTINATION)) await toFields(user, dialog);
  if (on(dialog, FIELDS)) {
    await user.click(within(dialog).getByRole("button", { name: "Next" }));
  }
  await within(dialog).findByRole("heading", { name: REVIEW });
}

export async function toDestination(user: UserEvent, dialog: HTMLElement): Promise<void> {
  while (!on(dialog, DESTINATION)) {
    await user.click(within(dialog).getByRole("button", { name: "Back" }));
  }
  await within(dialog).findByRole("heading", { name: DESTINATION });
}

export async function pickSite(user: UserEvent, dialog: HTMLElement, id: string): Promise<void> {
  await user.click(
    within(dialog).getByRole("button", { name: SITE_NAMES[id] ?? new RegExp(`^${id}`) }),
  );
}

export async function pickCollection(
  user: UserEvent,
  dialog: HTMLElement,
  name: string,
): Promise<void> {
  await user.click(
    await within(dialog).findByRole("button", { name: COLLECTION_LABELS[name] ?? name }),
  );
}
