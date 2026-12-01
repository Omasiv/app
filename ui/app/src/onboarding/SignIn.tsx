import { Button, Notice, toast } from "@omasiv/components";
import { useEffect, useRef, useState } from "react";
import type { Account, Bridge, SignIn as Pending } from "@omasiv/bridge";
import { CancelAction } from "./CancelAction";
import { StepActions } from "./StepActions";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** The hosts the app signs in to in the browser, and what to call them. */
export const SIGN_IN_HOSTS = { "github.com": "GitHub", "gitlab.com": "GitLab" } as const;
export type SignInHost = keyof typeof SIGN_IN_HOSTS;

export interface SignInProps {
  bridge: Bridge;
  /** Which host to sign in to; GitHub when absent. */
  host?: SignInHost;
  onSignedIn(account: Account): void;
  /** Start straight away (the flow already asked: "Continue with GitHub"). */
  autoStart?: boolean;
  /** Offers a way back; Cancel also calls it when a sign-in was waiting. */
  onBack?(): void;
}

/** GitHub sign-in through the device flow: show the code, wait for the browser. */
export function SignIn({
  bridge,
  host = "github.com",
  onSignedIn,
  autoStart,
  onBack,
}: SignInProps) {
  const name = SIGN_IN_HOSTS[host];
  const [pending, setPending] = useState<Pending | null>(null);
  const [error, setError] = useState("");
  const [starting, setStarting] = useState(false);
  // The sign-in the user is waiting on; anything else that settles is ignored.
  const current = useRef("");

  useEffect(
    () => () => {
      // Leaving the screen ends a sign-in still waiting.
      if (current.current) void bridge.cancelSignIn(current.current).catch(() => {});
    },
    [bridge],
  );

  // The code's time left, ticking once a second while the code is on screen.
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!pending) return;
    setNow(Date.now());
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, [pending]);
  const leftMs = pending ? Math.max(0, Date.parse(pending.expiresAt) - now) : 0;
  const clock = `${Math.floor(leftMs / 60000)}:${String(Math.floor((leftMs % 60000) / 1000)).padStart(2, "0")}`;

  const start = async () => {
    setError("");
    setStarting(true);
    try {
      const s = await bridge.startSignIn({ host });
      current.current = s.id;
      setPending(s);
      bridge.waitSignIn(s.id).then(
        (a) => {
          if (current.current !== s.id) return;
          current.current = "";
          // The screen changes at once, so say it here for people who can't see it change.
          toast({ title: `Signed in to ${name}`, kind: "success" });
          onSignedIn(a);
        },
        (e) => {
          if (current.current !== s.id) return; // cancelled by the user
          current.current = "";
          setPending(null);
          setError(message(e));
        },
      );
    } catch (e) {
      setError(message(e));
    } finally {
      setStarting(false);
    }
  };

  const cancel = () => {
    const id = current.current;
    current.current = "";
    setPending(null);
    if (id) void bridge.cancelSignIn(id).catch(() => {});
    onBack?.();
  };
  const started = useRef(false);
  useEffect(() => {
    if (autoStart && !started.current) {
      started.current = true;
      void start();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [autoStart]);

  const copy = async () => {
    if (!pending) return;
    try {
      await navigator.clipboard.writeText(pending.userCode);
      toast({ title: "Code copied", kind: "success" });
    } catch {
      // Nothing to say: the code is on screen to type.
    }
  };

  return (
    <section className="pr-signin as-signin" aria-labelledby="pr-signin-title">
      <h1 id="pr-signin-title" tabIndex={-1} className="as-focus">
        Sign in with {name}
      </h1>
      {error && <Notice kind="error">{error}</Notice>}
      {!pending ? (
        <>
          <p>{name} shows a page asking you to approve this app. You'll type a short code there.</p>
          <ul className="as-details" role="list">
            <li>It reaches only the repositories you choose.</li>
            <li>You stay signed in; no tokens to paste.</li>
          </ul>
          <StepActions className="as-footer">
            {onBack ? <Button onPress={onBack}>Back</Button> : <span />}
            <span className="as-end">
              <CancelAction />
              <Button variant="primary" disabled={starting} onPress={start}>
                {error ? "Try again" : starting ? "Starting…" : `Sign in with ${name}`}
              </Button>
            </span>
          </StepActions>
        </>
      ) : (
        <>
          <p>Enter this code on {name}:</p>
          <p className="as-code" aria-live="polite" tabIndex={0}>
            {pending.userCode}
          </p>
          <p className="pr-status as-wait">
            <span className="as-bar" aria-hidden="true" />
            {leftMs > 0
              ? `Waiting for ${name}. The code expires in ${clock}.`
              : `The code has expired. Start again to get a new one.`}
          </p>
          <StepActions className="as-footer">
            <Button variant="link" onPress={cancel}>
              Cancel sign-in
            </Button>
            <span className="as-end">
              <Button onPress={copy}>Copy code</Button>
              <Button
                variant="primary"
                onPress={() => void bridge.openUrl(pending.verificationUri)}
              >
                Open {pending.verificationUri.replace(/^https:\/\//, "")} ↗
              </Button>
            </span>
          </StepActions>
        </>
      )}
    </section>
  );
}
