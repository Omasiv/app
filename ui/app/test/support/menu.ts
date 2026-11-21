import { screen } from "@testing-library/react";
import type userEvent from "@testing-library/user-event";

/** Opens the menu button called `menu` and picks the item called `item`. */
export async function pick(
  user: ReturnType<typeof userEvent.setup>,
  menu: string,
  item: string | RegExp,
) {
  await user.click(await screen.findByRole("button", { name: menu }));
  await user.click(await screen.findByRole("menuitem", { name: item }));
}
