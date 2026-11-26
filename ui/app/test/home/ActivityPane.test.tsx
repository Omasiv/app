import { expect, test } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { ActivityPane } from "../../src/home/ActivityPane";
import { renderScreen } from "../support/render";

test("scrolling the activity list keeps the type filter and selection in its fixed bar", () => {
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
  expect(screen.getByRole("radiogroup", { name: "Activity type" })).toBeTruthy();
  fireEvent.click(screen.getByRole("radio", { name: "Published" }));
  list.scrollTop = 0;
  fireEvent.scroll(list);
  expect(bar.hasAttribute("data-compact")).toBe(false);
  // Returning to the top preserves the selected activity type.
  expect(screen.getByRole("radio", { name: "Published" }).getAttribute("aria-checked")).toBe(
    "true",
  );
});
