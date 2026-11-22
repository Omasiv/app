import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createMemoryRouter, RouterProvider } from "react-router";
import { expect, test, vi } from "vitest";
import { RouteError } from "../../src/errors";

test("a screen that throws shows a way on, and Try again draws it again", async () => {
  vi.spyOn(console, "error").mockImplementation(() => {});
  let fail = true;
  function Flaky() {
    if (fail) throw new Error("boom");
    return <p>fine now</p>;
  }
  const router = createMemoryRouter(
    [
      { path: "/home", element: <p>home</p>, errorElement: <RouteError /> },
      { path: "/sites/:siteId/media", element: <Flaky />, errorElement: <RouteError /> },
      { path: "/sites/:siteId/overview", element: <p>overview</p>, errorElement: <RouteError /> },
    ],
    { initialEntries: ["/home", "/sites/s1/media"], initialIndex: 1 },
  );
  const user = userEvent.setup();
  render(<RouterProvider router={router} />);
  expect(await screen.findByText("This screen ran into a problem")).toBeTruthy();
  expect(screen.getByText("boom")).toBeTruthy();
  expect(screen.getByRole("button", { name: "Site overview" })).toBeTruthy();
  fail = false;
  await user.click(screen.getByRole("button", { name: "Try again" }));
  expect(await screen.findByText("fine now")).toBeTruthy();
});

test("Site overview leaves a broken screen", async () => {
  vi.spyOn(console, "error").mockImplementation(() => {});
  const Broken = () => {
    throw new Error("nope");
  };
  const router = createMemoryRouter(
    [
      { path: "/sites/:siteId/media", element: <Broken />, errorElement: <RouteError /> },
      { path: "/sites/:siteId/overview", element: <p>overview</p>, errorElement: <RouteError /> },
    ],
    { initialEntries: ["/sites/s1/media"] },
  );
  render(<RouterProvider router={router} />);
  await userEvent.setup().click(await screen.findByRole("button", { name: "Site overview" }));
  expect(await screen.findByText("overview")).toBeTruthy();
});
