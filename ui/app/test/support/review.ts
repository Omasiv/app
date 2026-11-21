import { expect, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import type { UserEvent } from "@testing-library/user-event";

/** In the open publish review: waits for the changes to load, then presses its Publish button. */
export async function publishThroughReview(user: UserEvent) {
  const dialog = await screen.findByRole("dialog");
  await vi.waitFor(() =>
    expect(within(dialog).getByRole("button", { name: /^Publish/ })).toHaveProperty(
      "disabled",
      false,
    ),
  );
  await user.click(within(dialog).getByRole("button", { name: /^Publish/ }));
}

/** Closes the publish review once it has published. */
export async function closeReview(user: UserEvent) {
  await user.click(
    within(await screen.findByRole("dialog")).getByRole("button", { name: "Close" }),
  );
}
