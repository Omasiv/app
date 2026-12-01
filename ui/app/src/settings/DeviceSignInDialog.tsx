import { useEffect, useRef } from "react";
import type { Account, Bridge } from "@omasiv/bridge";
import { Button } from "@omasiv/components";
import { Spinner } from "../loading";
import { SignInGrants, useDeviceSignIn, type SignInHost } from "../onboarding/SignIn";
import { AddDialog, AddStep } from "./AddDialog";

/**
 * Sign in to GitHub or GitLab from Settings > Git hosts, in the add dialog. Stays in Settings:
 * Cancel and Esc close it and end a sign-in still waiting, and nothing else is left behind.
 */
export function DeviceSignInDialog({
  bridge,
  open,
  host,
  onClose,
  onSignedIn,
}: {
  bridge: Bridge;
  open: boolean;
  host: SignInHost;
  onClose(): void;
  onSignedIn(account: Account): void;
}) {
  const s = useDeviceSignIn({ bridge, host, onSignedIn });
  const { name, pending, error, starting, leftMs, clock, start, cancel, copy } = s;

  // The dialog shows the code only while open; closing it ends a sign-in still waiting.
  const wasOpen = useRef(open);
  useEffect(() => {
    if (wasOpen.current && !open) cancel();
    wasOpen.current = open;
  }, [open, cancel]);

  const primary = pending
    ? "Waiting…"
    : starting
      ? "Starting…"
      : error
        ? "Try again"
        : "Get a code";

  return (
    <AddDialog
      open={open}
      title={`Sign in with ${name}`}
      description="Connects this device to your account. The sign-in stays in the keychain."
      primaryLabel={primary}
      primaryDisabled={!!pending || starting}
      error={error || undefined}
      onSubmit={() => void start()}
      onClose={onClose}
    >
      {pending ? (
        <>
          <AddStep n={1} title={`Enter this code on ${name}`} done>
            <p className="svc-code" aria-live="polite" tabIndex={0}>
              {pending.userCode}
            </p>
            <div className="svc-codebtns">
              <Button onPress={copy}>
                Copy code <kbd aria-hidden="true">⌘C</kbd>
              </Button>
              <Button
                variant="primary"
                onPress={() => void bridge.openUrl(pending.verificationUri)}
              >
                Open {pending.verificationUri.replace(/^https:\/\//, "")} ↗
              </Button>
            </div>
          </AddStep>
          <AddStep n={2} title="Approve in your browser">
            <p className="svc-wait" role="status">
              <Spinner />
              {leftMs > 0
                ? `Waiting for ${name}. The code works for ${clock} more.`
                : "The code has expired. Close this and start again to get a new one."}
            </p>
          </AddStep>
        </>
      ) : (
        <SignInGrants name={name} />
      )}
    </AddDialog>
  );
}
