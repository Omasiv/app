import { expect, test } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { ActivityPane } from "../../src/home/ActivityPane";
import { renderScreen } from "../support/render";

test("scrolling the list folds the title and filters into one row; the top unfolds it", () => {
  renderScreen(
    <ActivityPane
      items={[]}
      siteName={() => "Site"}
      sites={[
        { id: "a", name: "A" },
        { id: "b", name: "B" },
      ]}
      loading={false}
      onOpen={() => {}}
    />,
  );
  const pane = screen.getByRole("complementary", { name: "Activity across sites" });
  const bar = pane.querySelector(".hm-actbar")!;
  const list = pane.querySelector(".hm-scroll")!;
  expect(bar.hasAttribute("data-compact")).toBe(false);
  list.scrollTop = 40;
  fireEvent.scroll(list);
  expect(bar.hasAttribute("data-compact")).toBe(true);
  // Folded, the type filter is a picker like the site one, so nothing is clipped.
  expect(screen.queryByRole("radiogroup", { name: "Activity type" })).toBeNull();
  const pick = screen.getByRole("combobox", { name: "Activity type" });
  fireEvent.change(pick, { target: { value: "publish" } });
  list.scrollTop = 0;
  fireEvent.scroll(list);
  expect(bar.hasAttribute("data-compact")).toBe(false);
  // Unfolded again, the choice made in the picker carries over.
  expect(screen.getByRole("radio", { name: "Published" }).getAttribute("aria-checked")).toBe(
    "true",
  );
});
