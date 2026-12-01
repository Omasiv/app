import { expect, test, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { GithubAccounts } from "../../src/settings/GithubAccounts";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

test("a GitLab account can be added from the accounts list, and shows as signed in", async () => {
  const b = createFakeBridge(sampleSeed());
  const changed = vi.fn();
  const user = userEvent.setup();
  render(<GithubAccounts bridge={b} accounts={[]} sites={[]} onChanged={changed} />);
  await user.click(screen.getByRole("button", { name: "+ Add GitLab account" }));
  await user.click(screen.getByRole("button", { name: "Get a code" }));
  expect(await screen.findByText(/enter this code on gitlab/i)).toBeTruthy();
  expect(b.calls.find((c) => c.method === "startSignIn")?.args).toEqual([{ host: "gitlab.com" }]);
  b.resolveSignIn("signin1");
  await vi.waitFor(() =>
    expect(changed).toHaveBeenCalledWith([
      expect.objectContaining({ auth: "gitlab-oauth", host: "gitlab.com" }),
    ]),
  );
  expect(screen.getByRole("button", { name: "+ Add GitLab account" })).toBeTruthy();
});

test("a signed-in GitLab account reads Signed in, not Token", () => {
  const b = createFakeBridge(sampleSeed());
  render(
    <GithubAccounts
      bridge={b}
      sites={[]}
      onChanged={() => {}}

      accounts={[
        {
          id: "g1",
          host: "gitlab.com",
          kind: "gitlab",
          username: "sid",
          label: "sid@gitlab.com",
          createdAt: "2026-11-21T00:00:00Z",
          auth: "gitlab-oauth",
          remoteId: "77",
        },
      ]}
    />,
  );
  expect(screen.getByText("Signed in")).toBeTruthy();
});
