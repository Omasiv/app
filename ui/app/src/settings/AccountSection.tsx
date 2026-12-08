import { Button, Chip, Notice, StatusBadge, TextField } from "@omasiv/components";
import { AddDialog, AddStep } from "./AddDialog";
import { ServicePage } from "./ServicePage";
import { useEffect, useRef, useState, type ReactNode } from "react";

import { errorText } from "@omasiv/bridge";
import { Spinner } from "../loading";

/** One account as the section shows it. */
export interface AccountRow {
  id: string;
  /** The account's name: a handle or address. */
  name: string;
  /** The monospace line under it: a DID, or display name and server. */
  sub: string | string[];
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
  /** The page title, e.g. "Bluesky and Standard.site". */
  title: string;
  /** One line under the title. */
  pageHelp: string;
  /** The header button: "Add account". */
  addLabel: string;
  /** The add dialog's title: "Add a Bluesky account". */
  dialogTitle: string;
  /** The dialog's one line on what the service needs. */
  description: string;
  /** The empty state's heading and sentence. */
  emptyTitle: string;
  emptyText: string;
  fieldLabel: string;
  /** The example, shown in the empty field: "e.g. alice.bsky.social". */
  placeholder: string;
  /** A hint under the field; omitted when the placeholder says enough. */
  help?: string;
  /** The first step's title: "Your Bluesky handle", "Your server". */
  stepTitle: string;
  /** Step 2 before sign-in: what happens in the browser, in the design's words. */
  signInText: string;
  /** The host the browser opens, named while waiting; defaults to what the user typed. */
  signInHost?: string;
  /** One-tap common values for the first field, e.g. Fediverse servers. */
  chips?: string[];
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
        <span className="pr-name-line">
          <strong>{r.name}</strong>
          {v.pill}
        </span>
        {(Array.isArray(r.sub) ? r.sub : [r.sub]).map((line, i) => (
          <span key={i} className="pr-sub">
            {line}
          </span>
        ))}
        <span className="pr-acct-uses">
          {used ? `Used by ${siteNames(r.sites)}` : "Not used by any site yet"}
        </span>
        {r.reauth && <span className="pr-acct-uses pr-acct-warn">{r.reauth.note}</span>}
      </span>
      {v.actions}
      <Button variant="dangerQuiet" aria-label={`Remove ${r.name}`} onPress={v.onAskRemove}>
        Remove
      </Button>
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
                  <Button
                    onPress={() => v.onOpenSite!(r.sites[0]!.id)}
                  >{`Open ${r.sites[0]!.name} settings`}</Button>
                )}
                <Button onPress={v.onCancelRemove}>OK</Button>
              </span>
            </>
          ) : (
            <>
              <p>{`Remove ${r.name} from this device?`}</p>
              <p>{r.keeps ?? "You can sign in again later. Nothing on the server is deleted."}</p>
              {v.removeError && <Notice kind="error">{v.removeError}</Notice>}
              <span className="pr-acct-strip-actions">
                <Button onPress={v.onCancelRemove}>Cancel</Button>
                <Button variant="danger" onPress={v.onConfirmRemove}>
                  Remove
                </Button>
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
  const [listError, setListError] = useState("");
  const [confirm, setConfirm] = useState<string | null>(null);
  const [removeError, setRemoveError] = useState("");
  const live = useRef(true);
  const cancelled = useRef(new Set<string>());
  const props = useRef(p);
  props.current = p;

  useEffect(() => {
    live.current = true;
    props.current.list().then(
      (l) => live.current && (setItems(l), setLoaded(true)),
      (e) => live.current && (setListError(errorText(e)), setLoaded(true)),
    );
    return () => {
      live.current = false;
    };
  }, [p.source]);

  const rows = items.map((x) => ({ x, r: p.row(x) }));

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

  const host = p.signInHost ?? value.trim();
  const stepOne = (
    <AddStep n={1} title={p.stepTitle} done={!!value.trim()}>
      {waiting ? (
        <p className="svc-step-text">{value.trim()}</p>
      ) : (
        <>
          <TextField
            label={p.fieldLabel}
            value={value}
            onChange={setValue}
            placeholder={p.placeholder}
            help={p.help}
            input={{
              autoComplete: p.autoComplete ?? "off",
              "aria-invalid": error ? true : undefined,
            }}
          />
          {p.chips && !value.trim() && (
            <div className="svc-chips" role="group" aria-label="Fill in a common value">
              {p.chips.map((c) => (
                <Chip key={c} onPress={() => setValue(c)}>
                  {c}
                </Chip>
              ))}
            </div>
          )}
        </>
      )}
    </AddStep>
  );
  const stepTwo = !waiting ? (
    <AddStep n={2} title="Approve in your browser">
      <p className="svc-step-text">{p.signInText}</p>
    </AddStep>
  ) : waiting.needsCode ? (
    <AddStep n={2} title="Paste the code from your browser" done={!!code.trim()}>
      <TextField
        label="Code"
        value={code}
        onChange={setCode}
        placeholder="e.g. 7Gx2-Q9pL"
        help="Some servers show a code instead of returning to the app."
        input={{ autoComplete: "off", "aria-invalid": error ? true : undefined }}
      />
    </AddStep>
  ) : (
    <AddStep n={2} title="Approve in your browser">
      <div className="svc-wait" role="status" aria-live="polite">
        <Spinner label="Waiting for approval" />
        <span>We opened {host}. Come back here when you&apos;ve allowed access.</span>
      </div>
      <div>
        <Button onPress={() => p.openUrl(waiting.authUrl)}>Open the browser again</Button>
      </div>
    </AddStep>
  );
  const waitingBody = (
    <>
      {stepOne}
      {stepTwo}
    </>
  );

  const submit = () => {
    if (!waiting) void signIn(value);
    else if (waiting.needsCode) void submitCode();
  };
  const closeDialog = () => {
    if (waiting) void cancel();
    else {
      setOpen(false);
      setError("");
    }
  };

  return (
    <>
      <ServicePage
        title={p.title}
        help={p.pageHelp}
        addLabel={p.addLabel}
        onAdd={() => setOpen(true)}
        emptyTitle={p.emptyTitle}
        emptyText={p.emptyText}
        count={rows.length}
        loaded={loaded}
        error={listError || undefined}
      >
        <ul className="pr-acct-list">
          {rows.map(({ r }) => (
            <AccountRowView
              key={r.id}
              row={r}
              onOpenSite={p.onOpenSite}
              pill={
                <StatusBadge state={r.reauth ? "warn" : "published"} detail={r.reauth?.note}>
                  {r.reauth ? r.reauth.label : "Connected"}
                </StatusBadge>
              }
              actions={
                r.reauth || r.signInAs ? (
                  <Button
                    variant={r.reauth ? "primary" : "default"}
                    disabled={busy}
                    title="Refresh this device's sign-in (new permissions, a revoked session). The account and its sites stay as they are."
                    onPress={() => void signIn(r.reauth?.value ?? r.signInAs!)}
                  >
                    Sign in again
                  </Button>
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
      </ServicePage>
      <AddDialog
        open={open || waiting !== null}
        title={p.dialogTitle}
        description={p.description}
        footNote="Kept in the keychain on this device."
        needs="Signing in"
        primaryLabel={
          waiting ? (waiting.needsCode ? "Continue" : "Waiting…") : "Continue in browser"
        }
        primaryDisabled={waiting ? (waiting.needsCode ? !code.trim() : true) : !value.trim()}
        busy={busy && waiting === null}
        error={error || undefined}
        onSubmit={submit}
        onClose={closeDialog}
      >
        {waitingBody}
      </AddDialog>
    </>
  );
}
