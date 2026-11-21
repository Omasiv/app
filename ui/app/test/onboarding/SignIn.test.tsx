import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SignIn } from "../../src/onboarding/SignIn";
import { createFakeBridge } from "../support/fakeBridge";

const count = (b: ReturnType<typeof createFakeBridge>, m: string) =>
  b.calls.filter((c) => c.method === m).length;

describe("SignIn", () => {
  it("shows the code, opens the page and finishes", async () => {
    const b = createFakeBridge({});
    const done = vi.fn();
    const user = userEvent.setup();
    render(<SignIn bridge={b} onSignedIn={done} />);
    await user.click(screen.getByRole("button", { name: /sign in with github/i }));
    expect(await screen.findByText("WDJB-MJHT")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /copy/i }));
    expect(await navigator.clipboard.readText()).toBe("WDJB-MJHT");
    await user.click(screen.getByRole("button", { name: /open github.com\/login\/device/i }));
    expect(b.calls.find((c) => c.method === "openUrl")?.args).toEqual([
      "https://github.com/login/device",
    ]);
    b.resolveSignIn("signin1");
    await vi.waitFor(() =>
      expect(done).toHaveBeenCalledWith(expect.objectContaining({ auth: "github-app" })),
    );
  });

  it("expired code: shows why and tries again", async () => {
    const b = createFakeBridge({});
    const user = userEvent.setup();
    render(<SignIn bridge={b} onSignedIn={() => {}} />);
    await user.click(screen.getByRole("button", { name: /sign in with github/i }));
    await screen.findByText("WDJB-MJHT");
    b.expireSignIn("signin1");
    expect((await screen.findByRole("alert")).textContent).toMatch(/expired/);
    await user.click(screen.getByRole("button", { name: /try again/i }));
    await screen.findByText("WDJB-MJHT");
    expect(count(b, "startSignIn")).toBe(2);
  });

  it("cancel calls cancelSignIn once and returns to the start", async () => {
    const b = createFakeBridge({});
    const user = userEvent.setup();
    render(<SignIn bridge={b} onSignedIn={() => {}} />);
    await user.click(screen.getByRole("button", { name: /sign in with github/i }));
    await screen.findByText("WDJB-MJHT");
    await user.click(screen.getByRole("button", { name: /cancel/i }));
    expect(await screen.findByRole("button", { name: /sign in with github/i })).toBeTruthy();
    expect(count(b, "cancelSignIn")).toBe(1);
    expect(screen.queryByRole("alert")).toBeNull(); // cancelling is not an error
  });

  it("a failed start shows the error", async () => {
    const b = createFakeBridge({});
    b.fail("startSignIn", new Error("GitHub sign-in is not set up in this build"));
    const user = userEvent.setup();
    render(<SignIn bridge={b} onSignedIn={() => {}} />);
    await user.click(screen.getByRole("button", { name: /sign in with github/i }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/not set up/);
  });
});

describe("SignIn with GitLab", () => {
  it("asks gitlab.com, names GitLab, and finishes with a GitLab account", async () => {
    const b = createFakeBridge({});
    const done = vi.fn();
    const user = userEvent.setup();
    render(<SignIn bridge={b} host="gitlab.com" onSignedIn={done} />);
    expect(screen.getByRole("heading", { name: /sign in with gitlab/i })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /sign in with gitlab/i }));
    expect(await screen.findByText(/enter this code on gitlab/i)).toBeTruthy();
    expect(b.calls.find((c) => c.method === "startSignIn")?.args).toEqual([{ host: "gitlab.com" }]);
    b.resolveSignIn("signin1");
    await vi.waitFor(() =>
      expect(done).toHaveBeenCalledWith(
        expect.objectContaining({ auth: "gitlab-oauth", host: "gitlab.com" }),
      ),
    );
  });
});
