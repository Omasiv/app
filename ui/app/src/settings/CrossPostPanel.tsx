import { useEffect, useMemo, useState } from "react";
import type { PostTemplateInput, PostTemplatePreview } from "@pressroom/bridge";
import { OfflineNote, useOnline } from "../sync";
import { Note } from "./ss";

export type CrossKind = "bluesky" | "fediverse";

/** How one collection cross-posts. Bluesky uses linkCard, the fediverse visibility. */
export interface CrossColl {
  post: "explicit" | "auto" | "off";
  url: string;
  template: string;
  visibility?: "public" | "unlisted";
  linkCard?: boolean;
}
export interface CrossAccount {
  id: string;
  label: string;
}
export interface CrossSave {
  identityId: string;
  url: string;
  collections: Record<string, CrossColl>;
}

const DEFAULT_TEMPLATE = "{title} {url}";
/** The values every post text can use; a collection's own fields come after them. */
const BUILTIN = ["title", "url", "summary", "body", "tags", "date"];

type CollForm = Required<Pick<CrossColl, "post" | "template" | "visibility" | "linkCard">>;
type Shown = PostTemplatePreview | { error: string };

/** A cross-post destination's settings (Bluesky, the fediverse): account, collections, post text and a preview. */
export function CrossPostPanel({
  kind,
  name,
  on,
  accounts,
  current,
  signedOutAs,
  noAccount,
  initial,
  fieldNames,
  preview,
  invalid,
  onOpenServices,
  onSave,
  onTurnOff,
  onDirty,
}: {
  kind: CrossKind;
  name: string;
  on: boolean;
  accounts: CrossAccount[];
  /** The account the site posts as now, when on. */
  current?: string;
  /** Set when this device has no working sign-in for `current`. */
  signedOutAs?: string;
  noAccount: string;
  initial: { url: string; collections: Record<string, CrossColl> };
  /** Each collection's field names, offered as post text values. */
  fieldNames: Record<string, string[]>;
  /** The post a text makes for the collection's latest entry (the core builds it, so it matches the real post). */
  preview(input: PostTemplateInput): Promise<PostTemplatePreview>;
  /** The settings file exists but is invalid: nothing is posted until it is fixed or turned off. */
  invalid?: string;
  onOpenServices(): void;
  onSave(input: CrossSave): Promise<void>;
  onTurnOff(): Promise<void>;
  onDirty(dirty: boolean): void;
}) {
  const online = useOnline();
  const names = Object.keys(initial.collections);
  const start = useMemo(
    () => ({
      identityId: on
        ? (accounts.find((a) => a.label === current)?.id ?? "")
        : (accounts[0]?.id ?? ""),
      url: initial.url,
      colls: Object.fromEntries(
        Object.entries(initial.collections).map(([k, c]): [string, CollForm] => [
          k,
          {
            post: c.post,
            template: c.template || DEFAULT_TEMPLATE,
            visibility: c.visibility ?? "public",
            linkCard: c.linkCard ?? true,
          },
        ]),
      ),
    }),
    [initial, on, accounts, current],
  );
  const [form, setForm] = useState(start);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");
  const [confirmOff, setConfirmOff] = useState(false);
  const dirty = JSON.stringify(form) !== JSON.stringify(start);
  useEffect(() => onDirty(dirty), [dirty, onDirty]);
  useEffect(() => () => onDirty(false), [onDirty]);
  const set = (patch: Partial<typeof form>) => setForm((f) => ({ ...f, ...patch }));

  const setColl = (n: string, patch: Partial<CollForm>) =>
    setForm((f) => ({ ...f, colls: { ...f.colls, [n]: { ...f.colls[n], ...patch } } }));
  const insert = (n: string, token: string) => {
    const el = document.getElementById(`ow-text-${kind}-${n}`) as HTMLTextAreaElement | null;
    const t = form.colls[n].template;
    const at = el?.selectionStart ?? t.length;
    setColl(n, { template: t.slice(0, at) + token + t.slice(el?.selectionEnd ?? at) });
    el?.focus();
  };

  // The preview of each posting collection, from the core, once typing pauses.
  const [shown, setShown] = useState<Record<string, Shown>>({});
  const watched = JSON.stringify([
    form.url,
    names.map((n) => [n, form.colls[n].post !== "off", form.colls[n].template]),
  ]);
  useEffect(() => {
    let live = true;
    const timer = setTimeout(() => {
      for (const n of names) {
        const c = form.colls[n];
        if (c.post === "off") continue;
        preview({
          kind,
          collection: n,
          template: c.template,
          siteUrl: form.url || "https://example.com",
          urlPattern: initial.collections[n].url || "/{slug}/",
        })
          .then((p) => live && setShown((o) => ({ ...o, [n]: p })))
          .catch(
            (e) =>
              live &&
              setShown((o) => ({
                ...o,
                [n]: { error: e instanceof Error ? e.message : String(e) },
              })),
          );
      }
    }, 200);
    return () => {
      live = false;
      clearTimeout(timer);
    };
    // watched stands for form.url and every collection's mode and text.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [watched, kind]);

  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setProblem("");
    try {
      await fn();
    } catch (e) {
      setProblem(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };
  const save = () =>
    run(() =>
      onSave({
        identityId: form.identityId,
        url: form.url,
        collections: Object.fromEntries(
          names.map((n) => {
            const c = form.colls[n];
            return [
              n,
              {
                ...initial.collections[n],
                post: c.post,
                template: c.template,
                ...(kind === "fediverse" ? { visibility: c.visibility } : { linkCard: c.linkCard }),
              },
            ];
          }),
        ),
      }),
    );

  const invalidNote = invalid && (
    <Note
      tone="a"
      action={
        <button type="button" disabled={busy || !online} onClick={() => void run(onTurnOff)}>
          Turn off {name} posting
        </button>
      }
    >
      This site's {name} settings are invalid, so nothing is posted: {invalid}
    </Note>
  );

  if (!on && accounts.length === 0) {
    return (
      <div className="ow-body">
        {invalidNote}
        <Note
          tone="a"
          action={
            <button type="button" onClick={onOpenServices}>
              Sign in in Settings › Services
            </button>
          }
        >
          {noAccount} Sign in once in Settings, then pick it here.
        </Note>
      </div>
    );
  }
  return (
    <form
      className="ow-body"
      onSubmit={(ev) => {
        ev.preventDefault();
        void save();
      }}
    >
      {problem && (
        <Note tone="r" role="alert">
          {problem}
        </Note>
      )}
      {invalidNote}
      <OfflineNote online={online} needs={`Changing the ${name} settings`} />
      {signedOutAs && (
        <Note
          tone="a"
          action={
            <button type="button" onClick={onOpenServices}>
              Sign in in Settings › Services
            </button>
          }
        >
          Sign in as {signedOutAs} to post from this device.
        </Note>
      )}
      <div className="ow-grid">
        <label>
          Account
          <select
            className="ss-inp"
            value={form.identityId}
            onChange={(ev) => set({ identityId: ev.target.value })}
          >
            {on && !accounts.some((a) => a.label === current) && (
              <option value="">{current}</option>
            )}
            {accounts.map((a) => (
              <option key={a.id} value={a.id}>
                {a.label}
              </option>
            ))}
          </select>
        </label>
        <label>
          Site address
          <input
            className="ss-inp m"
            value={form.url}
            placeholder="https://example.com"
            onChange={(ev) => set({ url: ev.target.value })}
          />
        </label>
      </div>
      <fieldset className="ow-colls">
        <legend>Collections</legend>
        {names.map((n) => {
          const c = form.colls[n];
          const p = shown[n];
          const limit = p && !("error" in p) ? p.limit : 0;
          const count = p && !("error" in p) ? p.count : 0;
          const level = count > limit ? "over" : count > limit * 0.9 ? "near" : "";
          const mark = level === "over" ? "✕ " : level === "near" ? "! " : "";
          const values = [...BUILTIN, ...(fieldNames[n] ?? []).filter((f) => !BUILTIN.includes(f))];
          return (
            <div key={n} className="ow-coll">
              <span>{n}</span>
              <select
                className="ss-inp"
                aria-label={`Cross-post ${n}`}
                value={c.post}
                onChange={(ev) => setColl(n, { post: ev.target.value as CrossColl["post"] })}
              >
                <option value="off">Off</option>
                <option value="explicit">Ask on each publish</option>
                <option value="auto">Auto (posts on publish)</option>
              </select>
              {c.post !== "off" && (
                <div className="ow-coll-body">
                  {kind === "fediverse" ? (
                    <label>
                      Visibility for {n}
                      <select
                        className="ss-inp"
                        value={c.visibility}
                        onChange={(ev) =>
                          setColl(n, { visibility: ev.target.value as "public" | "unlisted" })
                        }
                      >
                        <option value="public">Public</option>
                        <option value="unlisted">Unlisted</option>
                      </select>
                    </label>
                  ) : (
                    <label className="ow-check">
                      <input
                        type="checkbox"
                        checked={c.linkCard}
                        onChange={(ev) => setColl(n, { linkCard: ev.target.checked })}
                      />
                      Attach a link card to {n}
                    </label>
                  )}
                  <div className="ow-text">
                    <label htmlFor={`ow-text-${kind}-${n}`}>Post text for {n}</label>
                    <textarea
                      id={`ow-text-${kind}-${n}`}
                      className="ss-inp m"
                      rows={3}
                      value={c.template}
                      onChange={(ev) => setColl(n, { template: ev.target.value })}
                    />
                    <span className="ow-chips" role="group" aria-label={`Values for ${n}`}>
                      {values.map((v) => (
                        <button
                          key={v}
                          type="button"
                          className="ow-chip"
                          aria-label={`Insert ${v} in ${n}`}
                          onClick={() => insert(n, `{${v}}`)}
                        >{`{${v}}`}</button>
                      ))}
                    </span>
                    <small className="pr-muted">
                      {"{body}"} is the entry's text without markup, cut to fit.{" "}
                      {kind === "fediverse"
                        ? "Each link counts as 23 characters."
                        : "A link counts in full, as part of the text."}
                    </small>
                  </div>
                  <div
                    className={`ow-prev${level === "over" ? " over" : ""}`}
                    aria-label={`Preview for ${n}`}
                  >
                    {p && "error" in p ? (
                      <p role="alert">{p.error}</p>
                    ) : p ? (
                      <>
                        <span className="pr-muted">
                          {p.hasEntry
                            ? `Preview, using “${p.entry}”`
                            : "Preview, with an example (no published entry yet)"}
                        </span>
                        <p>{p.text}</p>
                        <span
                          role="status"
                          className={`ow-cnt ${level}`}
                        >{`${mark}${count} / ${limit}`}</span>
                      </>
                    ) : (
                      <span className="pr-muted">Preview…</span>
                    )}
                  </div>
                </div>
              )}
            </div>
          );
        })}
      </fieldset>
      <div className="ow-foot">
        <span className="pr-muted">
          {dirty ? "Unsaved changes. " : ""}Saved to the site's settings file.
        </span>
        {on && (
          <button type="button" className="ow-turnoff" onClick={() => setConfirmOff(true)}>
            Turn off
          </button>
        )}
        {dirty && (
          <button type="button" onClick={() => setForm(start)}>
            Discard
          </button>
        )}
        <button type="submit" className="pr-primary" disabled={busy || !online || !dirty}>
          Save
        </button>
      </div>
      {confirmOff && (
        <div
          role="alertdialog"
          aria-labelledby={`ow-off-${kind}`}
          className="pr-dialog"
          onKeyDown={(e) => e.key === "Escape" && setConfirmOff(false)}
        >
          <p id={`ow-off-${kind}`}>
            Stop posting this site's entries to {name}? Posts already made stay, and entries keep
            their links to them.
          </p>
          <button type="button" autoFocus onClick={() => setConfirmOff(false)}>
            Cancel
          </button>
          <button
            type="button"
            className="pr-danger"
            onClick={() => {
              setConfirmOff(false);
              void run(onTurnOff);
            }}
          >
            Turn off {name}
          </button>
        </div>
      )}
    </form>
  );
}
