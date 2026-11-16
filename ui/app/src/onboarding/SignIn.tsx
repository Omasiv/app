import { useEffect, useRef, useState } from "react";
import type { Account, Bridge, SignIn as Pending } from "@pressroom/bridge";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

export interface SignInProps {
  bridge: Bridge;
  onSignedIn(account: Account): void;
}

/** GitHub sign-in through the device flow: show the code, wait for the browser. */
export function SignIn({ bridge, onSignedIn }: SignInProps) {
  const [pending, setPending] = useState<Pending | null>(null);
  const [error, setError] = useState("");
  const [starting, setStarting] = useState(false);
  const [copied, setCopied] = useState(false);
  // The sign-in the user is waiting on; anything else that settles is ignored.
  const current = useRef("");

  useEffect(
    () => () => {
      // Leaving the screen ends a sign-in still waiting.
      if (current.current) void bridge.cancelSignIn(current.current).catch(() => {});
    },
    [bridge],
  );

  const start = async () => {
    setError("");
    setCopied(false);
    setStarting(true);
    try {
      const s = await bridge.startSignIn({ host: "github.com" });
      current.current = s.id;
      setPending(s);
      bridge.waitSignIn(s.id).then(
        (a) => {
          if (current.current !== s.id) return;
          current.current = "";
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
  };

  const copy = async () => {
    if (!pending) return;
    try {
      await navigator.clipboard.writeText(pending.userCode);
      setCopied(true);
    } catch {
      setCopied(false);
    }
  };

  return (
    <section className="pr-signin" aria-labelledby="pr-signin-title">
      <h1 id="pr-signin-title">Sign in with GitHub</h1>
      {error && (
        <p role="alert" className="pr-error">{error}</p>
      )}
      {!pending ? (
        <>
          <p>Your sites stay in your GitHub repositories. Sign in so the app can read and save them.</p>
          <button type="button" className="pr-primary" onClick={start} disabled={starting}>
            {error ? "Try again" : "Sign in with GitHub"}
          </button>
        </>
      ) : (
        <>
          <p>Enter this code on GitHub:</p>
          <p className="pr-code" aria-live="polite">{pending.userCode}</p>
          <div className="pr-row">
            <button type="button" onClick={copy}>{copied ? "Copied" : "Copy code"}</button>
            <button type="button" className="pr-primary" onClick={() => void bridge.openUrl(pending.verificationUri)}>
              Open {pending.verificationUri.replace(/^https:\/\//, "")}
            </button>
            <button type="button" onClick={cancel}>Cancel</button>
          </div>
          <p className="pr-status">Waiting for you to finish in the browser…</p>
        </>
      )}
    </section>
  );
}
