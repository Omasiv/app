import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { Spinner } from "@pressroom/components";
import { errorText } from "@pressroom/bridge";

/** One account as the section shows it. */
export interface AccountRow {
  id: string;
  /** The account's name: a handle or address. */
  name: string;
  /** The monospace line under it: a DID, or display name and server. */
  sub: string;
  /** The sites that use this account (it can't be removed while any do). */
  sites: { id: string; name: string }[];
  /** This device's session can't do everything yet; signing in again with `value` fixes it. */
  reauth?: {
    value: string;
    note: string;
    /** The pill's word: "Signed out", "Needs sign-in". */ label: string;
  };
  /** Signing in again with this refreshes the session in place (no need to remove the account). */
  signInAs?: string;
  /** The letters in the avatar; "@" by default. */
  avatar?: string;
  /** The "can't remove" strip's two lines, when "post with this account" doesn't fit the service. */
  blocked?: { text: string; help: string };
  /** The confirm strip's second line, when the default ("You can sign in again later. Nothing on the server is deleted.") doesn't fit. */
  keeps?: string;
}

export interface AccountSectionProps<T extends { id: string }> {
  /** Reload the list when this changes (the bridge). */
  source: unknown;
  list(): Promise<T[]>;
  start(value: string): Promise<{ id: string; authUrl: string; needsCode?: boolean }>;
  submitCode?(id: string, code: string): Promise<void>;
  wait(id: string): Promise<T>;
  cancel(id: string): Promise<void>;
  remove(id: string): Promise<void>;
  openUrl(url: string): void;
  row(x: T): AccountRow;
  /** "Add a Bluesky account". */
  addLabel: string;
  fieldLabel: string;
  /** The example, shown in the empty field: "e.g. alice.bsky.social". */
  placeholder: string;
  help: string;
  autoComplete?: string;
  /** Open a site's settings (the link in the "can't remove" strip). */
  onOpenSite?(siteId: string): void;
}

/** "A", "A and B", "A, B and C", "A, B and 2 more". */
export function siteNames(sites: { name: string }[]): string {
  const n = sites.map((s) => s.name);
  if (n.length <= 1) return n.join("");
  if (n.length <= 3) return `${n.slice(0, -1).join(", ")} and ${n[n.length - 1]}`;
  return `${n[0]}, ${n[1]} and ${n.length - 2} more`;
}

export interface AccountRowViewProps {
  row: AccountRow;
  /** The status pill; none = no pill. */
  pill?: ReactNode;
  /** Extra buttons before Remove. */
  actions?: ReactNode;
  /** Shown under the row, full width (an edit form). */
  below?: ReactNode;
  confirming: boolean;
  removeError: string;
  onAskRemove(): void;
  onCancelRemove(): void;
  onConfirmRemove(): void;
  onOpenSite?(siteId: string): void;
}

/** One account in a service card: who, who uses it, its status, and Remove confirmed inline under the row. */
export function AccountRowView(v: AccountRowViewProps) {
  const r = v.row;
  const used = r.sites.length > 0;
  return (
    <li className="pr-acct-row">
      <span className="pr-avatar pr-avatar-md pr-avatar-at" aria-hidden="true">
        {r.avatar ?? "@"}
      </span>
      <span className="pr-acct-main">
        <strong>{r.name}</strong>
        <span className="pr-sub">{r.sub}</span>
        <span className="pr-acct-uses">
          {used ? `Used by ${siteNames(r.sites)}` : "Not used by any site yet"}
        </span>
        {r.reauth && <span className="pr-acct-uses pr-acct-warn">{r.reauth.note}</span>}
      </span>
      {v.pill ?? <span />}
      {v.actions}
      <button type="button" aria-label={`Remove ${r.name}`} onClick={v.onAskRemove}>
        Remove
      </button>
      {v.below}
      {v.confirming && (
        <div
          role="group"
          aria-label={`Remove ${r.name}`}
          className={`pr-acct-strip ${used ? "pr-acct-strip-warn" : "pr-acct-strip-bad"}`}
        >
          {used ? (
            <>
              <p>
                {r.blocked?.text ??
                  `${siteNames(r.sites)} ${r.sites.length === 1 ? "posts" : "post"} with this account.`}
              </p>
              <p>
                {r.blocked?.help ??
                  "Pick another account in each site's settings first, then you can remove it."}
              </p>
              <span className="pr-acct-strip-actions">
                {v.onOpenSite && (
                  <button
                    type="button"
                    onClick={() => v.onOpenSite!(r.sites[0]!.id)}
                  >{`Open ${r.sites[0]!.name} settings`}</button>
                )}
                <button type="button" onClick={v.onCancelRemove}>
                  OK
                </button>
              </span>
            </>
          ) : (
            <>
              <p>{`Remove ${r.name} from this device?`}</p>
              <p>{r.keeps ?? "You can sign in again later. Nothing on the server is deleted."}</p>
              {v.removeError && (
                <p role="alert" className="pr-error">
                  {v.removeError}
                </p>
              )}
              <span className="pr-acct-strip-actions">
                <button type="button" onClick={v.onCancelRemove}>
                  Cancel
                </button>
                <button type="button" className="pr-danger" onClick={v.onConfirmRemove}>
                  Remove
                </button>
              </span>
            </>
          )}
        </div>
      )}
    </li>
  );
}

type Waiting = { id: string; authUrl: string; needsCode: boolean };

/**
 * One service's accounts on this device (ADR 0053): a card of account rows,
 * then an "Add …" row that opens the sign-in form in the card's footer, never
 * inside an account's row. Same pattern for every service.
 */
export function AccountSection<T extends { id: string }>(p: AccountSectionProps<T>) {
  const [items, setItems] = useState<T[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [open, setOpen] = useState(false);
  const [value, setValue] = useState("");
  const [code, setCode] = useState("");
  const [waiting, setWaiting] = useState<Waiting | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [confirm, setConfirm] = useState<string | null>(null);
  const [removeError, setRemoveError] = useState("");
  const live = useRef(true);
  const cancelled = useRef(new Set<string>());
  const props = useRef(p);
  props.current = p;
  const fieldId = useId();
  const helpId = useId();
  const errId = useId();

  useEffect(() => {
    live.current = true;
    props.current.list().then(
      (l) => live.current && (setItems(l), setLoaded(true)),
      (e) => live.current && (setError(errorText(e)), setLoaded(true)),
    );
    return () => {
      live.current = false;
    };
  }, [p.source]);

  const rows = items.map((x) => ({ x, r: p.row(x) }));
  const formShown = loaded && (rows.length === 0 || open || waiting !== null);

  const finish = async (si: Waiting) => {
    try {
      const x = await props.current.wait(si.id);
      if (!live.current || cancelled.current.has(si.id)) return;
      setItems((l) =>
        l.some((y) => y.id === x.id) ? l.map((y) => (y.id === x.id ? x : y)) : [...l, x],
      );
      setValue("");
      setCode("");
      setWaiting(null);
      setOpen(false);
    } catch (e) {
      if (live.current && !cancelled.current.has(si.id)) {
        setError(errorText(e));
        setWaiting(null);
      }
    } finally {
      if (live.current && !cancelled.current.has(si.id)) setBusy(false);
    }
  };
  const signIn = async (v: string) => {
    setBusy(true);
    setError("");
    try {
      const si = await props.current.start(v);
      if (!live.current) {
        // The screen closed while the server was answering: nobody will finish this sign-in.
        void props.current.cancel(si.id).catch(() => {});
        return;
      }
      const w = { id: si.id, authUrl: si.authUrl, needsCode: !!si.needsCode };
      setWaiting(w);
      props.current.openUrl(si.authUrl);
      // With a pasted code the user finishes below; otherwise the browser calls back.
      if (!w.needsCode) await finish(w);
    } catch (e) {
      if (live.current) {
        setError(errorText(e));
        setBusy(false);
      }
    }
  };
  const submitCode = async () => {
    if (!waiting || !props.current.submitCode) return;
    setError("");
    try {
      await props.current.submitCode(waiting.id, code);
      await finish(waiting);
    } catch (e) {
      if (live.current) setError(errorText(e));
    }
  };
  const cancel = async () => {
    if (!waiting) return;
    cancelled.current.add(waiting.id);
    await props.current.cancel(waiting.id).catch(() => {});
    setWaiting(null);
    setBusy(false);
    setCode("");
    setError("");
  };
  const confirmRemove = async (id: string) => {
    setRemoveError("");
    try {
      await props.current.remove(id);
      setItems((l) => l.filter((y) => y.id !== id));
      setConfirm(null);
    } catch (e) {
      setRemoveError(errorText(e));
    }
  };

  return (
    <div className="pr-module pr-acct">
      {loaded && rows.length > 0 && (
        <ul className="pr-acct-list">
          {rows.map(({ r }) => (
            <AccountRowView
              key={r.id}
              row={r}
              onOpenSite={p.onOpenSite}
              pill={
                <span className={`pr-chip ${r.reauth ? "pr-chip-warn" : "pr-chip-ok"}`}>
                  {r.reauth ? r.reauth.label : "Connected"}
                </span>
              }
              actions={
                r.reauth || r.signInAs ? (
                  <button
                    type="button"
                    className={r.reauth ? "pr-primary" : undefined}
                    disabled={busy}
                    title="Refresh this device's sign-in (new permissions, a revoked session). The account and its sites stay as they are."
                    onClick={() => void signIn(r.reauth?.value ?? r.signInAs!)}
                  >
                    Sign in again
                  </button>
                ) : undefined
              }
              confirming={confirm === r.id}
              removeError={removeError}
              onAskRemove={() => {
                setConfirm(r.id);
                setRemoveError("");
              }}
              onCancelRemove={() => setConfirm(null)}
              onConfirmRemove={() => void confirmRemove(r.id)}
            />
          ))}
        </ul>
      )}
      {loaded && rows.length > 0 && !formShown && (
        <button type="button" className="pr-add-row" onClick={() => setOpen(true)}>
          {p.addLabel}
        </button>
      )}
      {formShown && (
        <div className="pr-acct-foot">
          {waiting ? (
            waiting.needsCode ? (
              <div>
                <p className="pr-acct-foot-title">Paste the code from your browser.</p>
                <p className="pr-muted">{`${value.trim()} shows a code after you allow access.`}</p>
                <form
                  className="pr-acct-form"
                  onSubmit={(ev) => {
                    ev.preventDefault();
                    void submitCode();
                  }}
                >
                  <label htmlFor={fieldId}>Code</label>
                  <input
                    id={fieldId}
                    value={code}
                    onChange={(ev) => setCode(ev.target.value)}
                    autoComplete="off"
                    aria-invalid={error ? true : undefined}
                    aria-describedby={error ? errId : undefined}
                  />
                  <span className="pr-acct-actions">
                    <button type="submit" className="pr-primary" disabled={!code.trim()}>
                      Submit
                    </button>
                    <button type="button" onClick={() => void cancel()}>
                      Cancel
                    </button>
                  </span>
                </form>
                {error && (
                  <p id={errId} role="alert" className="pr-error">
                    {error}
                  </p>
                )}
              </div>
            ) : (
              <div>
                <p className="pr-acct-foot-title">
                  <Spinner label="Waiting for approval" /> Approve in your browser.
                </p>
                <p className="pr-muted">{`We opened ${value.trim()} in your browser. Come back here when you've allowed access.`}</p>
                <span className="pr-acct-actions">
                  <button type="button" onClick={() => p.openUrl(waiting.authUrl)}>
                    Open again
                  </button>
                  <button type="button" onClick={() => void cancel()}>
                    Cancel
                  </button>
                </span>
              </div>
            )
          ) : (
            <form
              className="pr-acct-form"
              onSubmit={(ev) => {
                ev.preventDefault();
                void signIn(value);
              }}
            >
              <p className="pr-acct-foot-title">Sign in to add one</p>
              <label htmlFor={fieldId}>{p.fieldLabel}</label>
              <input
                id={fieldId}
                value={value}
                onChange={(ev) => setValue(ev.target.value)}
                placeholder={p.placeholder}
                autoComplete={p.autoComplete ?? "off"}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? `${helpId} ${errId}` : helpId}
              />
              <span className="pr-acct-actions">
                <button type="submit" className="pr-primary" disabled={busy || !value.trim()}>
                  Sign in
                </button>
                {rows.length > 0 && (
                  <button
                    type="button"
                    onClick={() => {
                      setOpen(false);
                      setError("");
                    }}
                  >
                    Cancel
                  </button>
                )}
              </span>
              <p id={helpId} className="pr-muted pr-acct-help">
                {p.help}
              </p>
              {error && (
                <p id={errId} role="alert" className="pr-error">
                  {error}
                </p>
              )}
            </form>
          )}
        </div>
      )}
      {!formShown && loaded && rows.length > 0 && error && (
        <p role="alert" className="pr-error pr-row-note">
          {error}
        </p>
      )}
    </div>
  );
}
