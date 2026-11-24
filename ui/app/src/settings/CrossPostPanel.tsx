import { Notice } from "@pressroom/components";
import { ruleSummary, ruleWord } from "../crosspost";
import { useEffect, useMemo, useRef, useState } from "react";
import type { PostTemplateInput, PostTemplatePreview } from "@pressroom/bridge";
import { OfflineNote, useOnline } from "../sync";

export type CrossKind = "bluesky" | "fediverse" | "micropub" | "devto";

/** How one collection cross-posts. Bluesky uses linkCard, the fediverse visibility. */
export interface CrossColl {
  post: "explicit" | "auto" | "off";
  url: string;
  /** Not used by dev.to, which posts the whole entry. */
  template?: string;
  visibility?: "public" | "unlisted";
  linkCard?: boolean;
  /** Micropub: also send the title as the post's name, and the tags as categories. */
  title?: boolean;
  tags?: boolean;
  /** dev.to: publish at once (else a draft), and send the cover; tags as above. */
  publish?: boolean;
  cover?: boolean;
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

type CollForm = Required<
  Pick<
    CrossColl,
    "post" | "template" | "visibility" | "linkCard" | "title" | "tags" | "publish" | "cover"
  >
>;
type Shown = PostTemplatePreview | { error: string };

const host = (url: string) => url.replace(/^https?:\/\//, "").replace(/\/.*$/, "") || "example.com";

/** Text with its links picked out, as a post shows them. */
function linkify(text: string) {
  return text.split(/(https?:\/\/\S+)/g).map((part, i) =>
    i % 2 ? (
      <span key={i} className="ow-link">
        {part}
      </span>
    ) : (
      part
    ),
  );
}

function BoltIcon() {
  return (
    <svg viewBox="0 0 24 24" width="12" height="12" aria-hidden="true" className="ow-bolt">
      <path d="M13 3L5 14h6l-1 7 8-11h-6z" />
    </svg>
  );
}

const MODES: { value: CrossColl["post"]; label: string }[] = [
  { value: "off", label: ruleWord("off") },
  { value: "explicit", label: ruleWord("explicit") },
  { value: "auto", label: ruleWord("auto") },
];

/** Never / Ask me / Always as one radio group: arrows move between them. */
function ModeControl({
  name,
  value,
  disabled,
  onChange,
}: {
  name: string;
  value: CrossColl["post"];
  disabled: boolean;
  onChange(v: CrossColl["post"]): void;
}) {
  const move = (dir: number) => {
    const at = MODES.findIndex((m) => m.value === value);
    onChange(MODES[(at + dir + MODES.length) % MODES.length].value);
  };
  return (
    <span className="ow-mseg" role="radiogroup" aria-label={`Cross-post mode for ${name}`}>
      {MODES.map((m) => (
        <button
          key={m.value}
          type="button"
          role="radio"
          aria-checked={value === m.value}
          aria-disabled={disabled || undefined}
          tabIndex={value === m.value ? 0 : -1}
          className={`${value === m.value ? "on" : ""}${m.value === "auto" ? " auto" : ""}`.trim()}
          onClick={() => !disabled && onChange(m.value)}
          onKeyDown={(ev) => {
            if (disabled) return;
            if (ev.key === "ArrowRight" || ev.key === "ArrowDown") move(1);
            else if (ev.key === "ArrowLeft" || ev.key === "ArrowUp") move(-1);
            else return;
            ev.preventDefault();
          }}
        >
          {m.value === "auto" && <BoltIcon />}
          {m.label}
        </button>
      ))}
    </span>
  );
}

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
            title: c.title ?? false,
            tags: c.tags ?? false,
            publish: c.publish ?? false,
            cover: c.cover ?? false,
          },
        ]),
      ),
    }),
    [initial, on, accounts, current],
  );
  const [form, setForm] = useState(start);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");
  // A refusal shows by the Save button; bring it into view if the cards pushed it off screen.
  const problemRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (problem) problemRef.current?.scrollIntoView?.({ block: "nearest" });
  }, [problem]);
  const [confirmOff, setConfirmOff] = useState(false);
  const dirty = JSON.stringify(form) !== JSON.stringify(start);
  useEffect(() => onDirty(dirty), [dirty, onDirty]);
  useEffect(() => () => onDirty(false), [onDirty]);
  const account =
    accounts.find((a) => a.id === form.identityId)?.label ??
    current ??
    (kind === "bluesky" ? "@you" : "you");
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
  // Which posting collection "What gets sent" shows: one at a time.
  const posting = names.filter((x) => form.colls[x].post !== "off");
  const [pick, setPick] = useState("");
  const n = posting.includes(pick) ? pick : (posting[0] ?? "");
  const watched = JSON.stringify([
    form.url,
    names.map((n) => [n, form.colls[n].post !== "off", form.colls[n].template]),
  ]);
  useEffect(() => {
    let live = true;
    const timer = setTimeout(() => {
      for (const n of names) {
        const c = form.colls[n];
        if (c.post === "off" || kind === "devto") continue;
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
            if (kind === "devto")
              return [
                n,
                {
                  ...initial.collections[n],
                  post: c.post,
                  publish: c.publish,
                  tags: c.tags,
                  cover: c.cover,
                },
              ];
            return [
              n,
              {
                ...initial.collections[n],
                post: c.post,
                template: c.template,
                ...(kind === "fediverse"
                  ? { visibility: c.visibility }
                  : kind === "micropub"
                    ? { title: c.title, tags: c.tags }
                    : { linkCard: c.linkCard }),
              },
            ];
          }),
        ),
      }),
    );

  const invalidNote = invalid && (
    <Notice
      kind="warn"
      actions={
        <button type="button" disabled={busy || !online} onClick={() => void run(onTurnOff)}>
          Turn off {name} posting
        </button>
      }
    >
      This site's {name} settings are invalid, so nothing is posted: {invalid}
    </Notice>
  );

  if (!on && accounts.length === 0) {
    return (
      <div className="ow-body">
        {invalidNote}
        <Notice
          kind="warn"
          actions={
            <button type="button" onClick={onOpenServices}>
              Sign in in Settings › Services
            </button>
          }
        >
          {noAccount} Sign in once in Settings, then pick it here.
        </Notice>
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
      {invalidNote}
      <OfflineNote online={online} needs={`Changing the ${name} settings`} />
      {signedOutAs && (
        <Notice
          kind="warn"
          actions={
            <button type="button" onClick={onOpenServices}>
              Sign in in Settings › Services
            </button>
          }
        >
          Sign in as {signedOutAs} to post from this device.
        </Notice>
      )}
      <section className="xs-card" aria-label="Where it posts">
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
      </section>
      <section className="xs-card" aria-labelledby={`xs-when-${kind}`}>
        <h4 id={`xs-when-${kind}`}>When to post, per collection</h4>
        <div className="xs-rules" role="group" aria-label="Collections">
          {names.map((x) => (
            <section
              key={x}
              className={`xs-rule${form.colls[x].post === "off" ? " off" : ""}`}
              aria-label={x}
            >
              <span className="ow-cn">{x}</span>
              <span className="ow-cs">{ruleSummary(form.colls[x].post)}</span>
              <ModeControl
                name={x}
                value={form.colls[x].post}
                disabled={!online}
                onChange={(post) => setColl(x, { post })}
              />
            </section>
          ))}
        </div>
      </section>
      {n && (
        <section className="xs-card" aria-labelledby={`xs-what-${kind}`}>
          <div className="xs-cardhd">
            <h4 id={`xs-what-${kind}`}>What gets sent</h4>
            {posting.length > 1 && (
              <span className="ow-mseg" role="radiogroup" aria-label="Collection to edit">
                {posting.map((x) => (
                  <button
                    key={x}
                    type="button"
                    role="radio"
                    aria-checked={x === n}
                    className={x === n ? "on" : ""}
                    onClick={() => setPick(x)}
                  >
                    {x}
                  </button>
                ))}
              </span>
            )}
          </div>
          {(() => {
            const c = form.colls[n];
            const p = shown[n];
            const ok = p && !("error" in p) ? p : undefined;
            const limit = ok?.limit ?? 0;
            const count = ok?.count ?? 0;
            const level =
              limit === 0 ? "" : count > limit ? "over" : count > limit * 0.9 ? "near" : "";
            const mark = level === "over" ? "✕ " : level === "near" ? "! " : "";
            const word =
              level === "over"
                ? `${count - limit} over the limit`
                : level === "near"
                  ? `${limit - count} left`
                  : "Fits";
            const values = (fieldNames[n] ?? []).filter((f) => !BUILTIN.includes(f));
            const off = c.post === "off";
            return (
              <>
                {!off && kind === "devto" && (
                  <div className="ow-cbody">
                    {c.post === "auto" && (
                      <span className="ow-auto">
                        <BoltIcon />
                        Posts automatically each time you publish {n}, without asking.
                      </span>
                    )}
                    <div className="ow-opt col">
                      <label>
                        <input
                          type="checkbox"
                          checked={c.publish}
                          onChange={(ev) => setColl(n, { publish: ev.target.checked })}
                        />
                        Publish at once instead of saving a draft
                      </label>
                      <label>
                        <input
                          type="checkbox"
                          checked={c.tags}
                          onChange={(ev) => setColl(n, { tags: ev.target.checked })}
                        />
                        Send the tags
                      </label>
                      <label>
                        <input
                          type="checkbox"
                          checked={c.cover}
                          onChange={(ev) => setColl(n, { cover: ev.target.checked })}
                        />
                        Send the entry's image as the cover
                      </label>
                    </div>
                    <span className="ow-hint">
                      {c.publish
                        ? "The whole entry is published on dev.to with a canonical link back to your site."
                        : "The whole entry is saved as a draft on dev.to with a canonical link back to your site. Check it there, then publish it yourself."}{" "}
                      The article is shown in the Cross-post dialog before it is sent.
                    </span>
                  </div>
                )}
                {!off && kind !== "devto" && (
                  <div className="ow-cbody">
                    {c.post === "auto" && (
                      <span className="ow-auto">
                        <BoltIcon />
                        Posts automatically each time you publish {n}, without asking.
                      </span>
                    )}
                    <div className="ow-wcol">
                      <div className="ow-text">
                        <label htmlFor={`ow-text-${kind}-${n}`}>Post text for {n}</label>
                        <textarea
                          id={`ow-text-${kind}-${n}`}
                          className={`ss-inp m${p && "error" in p ? " bad" : ""}`}
                          rows={3}
                          value={c.template}
                          onChange={(ev) => setColl(n, { template: ev.target.value })}
                        />
                      </div>
                      <div className="ow-vals">
                        <div className="ow-chips" role="group" aria-label={`Values for ${n}`}>
                          <span className="ow-lab">Values</span>
                          {BUILTIN.map((v) => (
                            <button
                              key={v}
                              type="button"
                              className="ow-chip"
                              aria-label={`Insert ${v} in ${n}`}
                              onClick={() => insert(n, `{${v}}`)}
                            >{`{${v}}`}</button>
                          ))}
                        </div>
                        <div className="ow-chips" role="group" aria-label={`${n} fields`}>
                          <span className="ow-lab">{n} fields</span>
                          {values.length === 0 && (
                            <span className="ow-none">no fields of its own</span>
                          )}
                          {values.map((v) => (
                            <button
                              key={v}
                              type="button"
                              className="ow-chip fm"
                              aria-label={`Insert ${v} in ${n}`}
                              onClick={() => insert(n, `{${v}}`)}
                            >{`{${v}}`}</button>
                          ))}
                        </div>
                        <span className="ow-hint">
                          {"{body}"} is the entry's text without markup, cut to fit.{" "}
                          {kind === "fediverse"
                            ? "Each link counts as 23 characters."
                            : kind === "micropub"
                              ? "Your server sets no length limit."
                              : "A link counts in full."}
                        </span>
                      </div>
                      {kind === "fediverse" ? (
                        <div className="ow-opt">
                          <span className="ow-lab">Visibility</span>
                          <span
                            className="ow-seg"
                            role="radiogroup"
                            aria-label={`Visibility for ${n} posts`}
                          >
                            {(["public", "unlisted"] as const).map((v) => (
                              <button
                                key={v}
                                type="button"
                                role="radio"
                                aria-checked={c.visibility === v}
                                className={c.visibility === v ? "on" : ""}
                                onClick={() => setColl(n, { visibility: v })}
                              >
                                {v === "public" ? "Public" : "Unlisted"}
                              </button>
                            ))}
                          </span>
                        </div>
                      ) : kind === "micropub" ? (
                        <div className="ow-opt col">
                          <label>
                            <input
                              type="checkbox"
                              checked={c.title}
                              onChange={(ev) => setColl(n, { title: ev.target.checked })}
                            />
                            Send the title as the post's name
                          </label>
                          <label>
                            <input
                              type="checkbox"
                              checked={c.tags}
                              onChange={(ev) => setColl(n, { tags: ev.target.checked })}
                            />
                            Send the tags as categories
                          </label>
                        </div>
                      ) : (
                        <label className="ow-opt">
                          <input
                            type="checkbox"
                            checked={c.linkCard}
                            onChange={(ev) => setColl(n, { linkCard: ev.target.checked })}
                          />
                          Attach a link card to {n}
                        </label>
                      )}
                    </div>
                    <div className="ow-pcol" aria-live="polite" aria-label={`Preview for ${n}`}>
                      <span className="ow-lab">
                        {ok
                          ? ok.hasEntry
                            ? `Preview, using “${ok.entry}”`
                            : `Example preview: no published entry in ${n} yet`
                          : "Preview…"}
                      </span>
                      <div className={`ow-post${p && "error" in p ? " err" : ""}`}>
                        {p && "error" in p ? (
                          <span className="ow-perr" role="alert">
                            {p.error}
                          </span>
                        ) : ok ? (
                          <>
                            <span className="ow-ph">
                              <span className={`ow-av ${kind}`} aria-hidden="true">
                                {account.replace(/^@/, "").slice(0, 1).toUpperCase()}
                              </span>
                              <b>{account}</b>
                              <span className="ow-when">now</span>
                              {kind === "fediverse" && c.visibility === "unlisted" && (
                                <span className="ow-badge">Unlisted</span>
                              )}
                            </span>
                            <span className="ow-pt">{linkify(ok.text)}</span>
                            {kind === "bluesky" && c.linkCard && (
                              <span className="ow-lcard">
                                <span className="ow-im" aria-hidden="true" />
                                <span className="ow-tx">
                                  <b>{ok.entry || "Your entry's title"}</b>
                                  <span>{host(form.url)}</span>
                                </span>
                              </span>
                            )}
                          </>
                        ) : null}
                      </div>
                      {ok && (
                        <div
                          className={`ow-lim ${level}`}
                          role="status"
                          aria-label={
                            limit === 0
                              ? `${count} characters, no limit`
                              : `${count} of ${limit} characters, ${level === "over" ? "over the limit" : level === "near" ? "near the limit" : "fits"}`
                          }
                        >
                          {limit === 0 ? (
                            <b>{`${count} characters`}</b>
                          ) : (
                            <>
                              <b>{`${mark}${count} / ${limit}`}</b>
                              <span className="ow-bar">
                                <i
                                  style={{
                                    width: `${Math.min(100, Math.round((count / limit) * 100))}%`,
                                  }}
                                />
                              </span>
                              <span>{word}</span>
                            </>
                          )}
                        </div>
                      )}
                    </div>
                  </div>
                )}
              </>
            );
          })()}
        </section>
      )}
      {problem && (
        <div ref={problemRef}>
          <Notice kind="error">{problem}</Notice>
        </div>
      )}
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
