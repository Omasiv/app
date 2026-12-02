import { useEffect, useRef, useState } from "react";
import type { Account, Bridge } from "@omasiv/bridge";
import { Button } from "@omasiv/components";
import { Spinner } from "../loading";
import { SignInGrants, useDeviceSignIn, type SignInHost } from "../onboarding/SignIn";
import { AddDialog, AddStep } from "./AddDialog";

/** How long the signed-in confirmation shows before the dialog hands back to Settings. */
const DONE_MS = 900;

/**
 * Sign in to GitHub or GitLab from Settings > Git hosts, in the add dialog. Stays in Settings:
 * Cancel and Esc close it and end a sign-in still waiting, and nothing else is left behind.
 * On success it shows "Signed in as …" for a moment, then hands the account back.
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
  // The account once the sign-in has gone through; the dialog confirms it before it closes.
  const [signedIn, setSignedIn] = useState<Account | null>(null);
  const delivered = useRef(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const deliver = (a: Account) => {
    if (delivered.current) return;
    delivered.current = true;
    onSignedIn(a);
  };
  const s = useDeviceSignIn({
    bridge,
    host,
    onSignedIn: (a) => {
      setSignedIn(a);
      timer.current = setTimeout(() => deliver(a), DONE_MS);
    },
  });
  const { name, pending, error, starting, leftMs, clock, start, cancel, copy } = s;

  // The dialog shows the code only while open; closing it ends a sign-in still waiting.
  const wasOpen = useRef(open);
  useEffect(() => {
    if (wasOpen.current && !open) {
      cancel();
    }
    if (!wasOpen.current && open) {
      delivered.current = false;
      setSignedIn(null);
    }
    wasOpen.current = open;
  }, [open, cancel]);

  const primary = signedIn
    ? "Done"
    : pending
      ? "Waiting…"
      : starting
        ? "Starting…"
        : error
          ? "Try again"
          : "Get a code";

  const finish = () => {
    clearTimeout(timer.current);
    if (signedIn) deliver(signedIn);
  };

  return (
    <AddDialog
      open={open}
      title={`Sign in with ${name}`}
      description="Connects this device to your account. The sign-in stays in the keychain."
      primaryLabel={primary}
      primaryDisabled={!signedIn && (!!pending || starting)}
      needs="Signing in"
      error={error || undefined}
      onSubmit={() => (signedIn ? finish() : void start())}
      onClose={onClose}
    >
      {signedIn ? (
        <AddStep n={1} title={`Signed in as ${signedIn.label}`} done>
          <p className="svc-wait" role="status">
            {`Connected to ${name} on this device.`}
          </p>
        </AddStep>
      ) : pending ? (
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
