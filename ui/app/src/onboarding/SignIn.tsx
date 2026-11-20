import { useEffect, useRef, useState } from "react";
import type { Account, Bridge, SignIn as Pending } from "@pressroom/bridge";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

export interface SignInProps {
  bridge: Bridge;
  onSignedIn(account: Account): void;
  /** Start straight away (the flow already asked: "Continue with GitHub"). */
  autoStart?: boolean;
  /** Offers a way back; Cancel also calls it when a sign-in was waiting. */
  onBack?(): void;
}

/** GitHub sign-in through the device flow: show the code, wait for the browser. */
export function SignIn({ bridge, onSignedIn, autoStart, onBack }: SignInProps) {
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

  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!pending) return;
    const t = setInterval(() => setNow(Date.now()), 15000);
    return () => clearInterval(t);
  }, [pending]);
  const minutes = pending ? Math.max(0, Math.ceil((Date.parse(pending.expiresAt) - now) / 60000)) : 0;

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
      setCopied(true);
    } catch {
      setCopied(false);
    }
  };

  return (
    <section className="pr-signin as-signin" aria-labelledby="pr-signin-title">
      <h1 id="pr-signin-title" tabIndex={-1} className="as-focus">Sign in with GitHub</h1>
      {error && (
        <p role="alert" className="pr-error">{error}</p>
      )}
      {!pending ? (
        <>
          <p>GitHub shows a page asking you to approve this app. You'll type a short code there.</p>
          <ul className="as-points">
            <li>It reaches only the repositories you choose.</li>
            <li>You stay signed in; no tokens to paste.</li>
          </ul>
          <div className="as-actions">
            {onBack && <button type="button" onClick={onBack}>Back</button>}
            <button type="button" className="pr-primary" onClick={start} disabled={starting}>
              {error ? "Try again" : starting ? "Starting…" : "Sign in with GitHub"}
            </button>
          </div>
        </>
      ) : (
        <>
          <p>Enter this code on GitHub:</p>
          <p className="pr-code as-code" aria-live="polite" tabIndex={0}>{pending.userCode}</p>
          <div className="as-actions">
            <button type="button" onClick={copy}>{copied ? "Copied" : "Copy code"} <kbd>⌘C</kbd></button>
            <button type="button" className="pr-primary" onClick={() => void bridge.openUrl(pending.verificationUri)}>
              Open {pending.verificationUri.replace(/^https:\/\//, "")} ↗
            </button>
            <button type="button" onClick={cancel}>Cancel</button>
          </div>
          <p className="pr-status as-wait"><span className="as-bar" aria-hidden="true" />Waiting for GitHub. The code works for {minutes} more {minutes === 1 ? "minute" : "minutes"}.</p>
        </>
      )}
    </section>
  );
}
