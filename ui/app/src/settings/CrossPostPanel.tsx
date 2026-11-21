import { useEffect, useMemo, useState } from "react";
import { OfflineNote, useOnline } from "../sync";
import { Note } from "./ss";
import { countPost, fillTemplate, POST_LIMIT, type CrossKind } from "./openWebText";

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
/** The latest entry, so the preview shows a real post. */
export interface CrossSample {
  title: string;
  slug: string;
  summary: string;
  tags: string[];
  date: string;
}

const DEFAULT_TEMPLATE = "{title} {url}";

const entryLink = (base: string, pattern: string, s: CrossSample) => {
  const [y = "2026", m = "01", d = "01"] = (s.date.slice(0, 10) || "2026-01-01").split("-");
  return (
    base.replace(/\/$/, "") +
    pattern.replace("{slug}", s.slug).replace("{year}", y).replace("{month}", m).replace("{day}", d)
  );
};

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
  sample,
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
  sample?: CrossSample;
  /** The settings file exists but is invalid: nothing is posted until it is fixed or turned off. */
  invalid?: string;
  onOpenServices(): void;
  onSave(input: CrossSave): Promise<void>;
  onTurnOff(): Promise<void>;
  onDirty(dirty: boolean): void;
}) {
  const online = useOnline();
  const names = Object.keys(initial.collections);
  const start = useMemo(() => {
    const all = Object.values(initial.collections);
    const base = all.find((c) => c.post !== "off") ?? all[0];
    return {
      identityId: on
        ? (accounts.find((a) => a.label === current)?.id ?? "")
        : (accounts[0]?.id ?? ""),
      url: initial.url,
      modes: Object.fromEntries(Object.entries(initial.collections).map(([k, c]) => [k, c.post])),
      template: base?.template || DEFAULT_TEMPLATE,
      visibility: base?.visibility ?? ("public" as const),
      linkCard: base?.linkCard ?? true,
    };
  }, [initial, on, accounts, current]);
  const [form, setForm] = useState(start);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");
  const [confirmOff, setConfirmOff] = useState(false);
  const dirty = JSON.stringify(form) !== JSON.stringify(start);
  useEffect(() => onDirty(dirty), [dirty, onDirty]);
  useEffect(() => () => onDirty(false), [onDirty]);
  const set = (patch: Partial<typeof form>) => setForm((f) => ({ ...f, ...patch }));

  const sampleEntry: CrossSample = sample ?? {
    title: "Your entry's title",
    slug: "your-entry",
    summary: "",
    tags: [],
    date: "",
  };
  const firstPattern = Object.values(initial.collections).find((c) => c.url)?.url ?? "/{slug}/";
  const preview = fillTemplate(form.template, {
    title: sampleEntry.title,
    summary: sampleEntry.summary,
    tags: sampleEntry.tags,
    url: entryLink(form.url || "https://example.com", firstPattern, sampleEntry),
  });
  const limit = POST_LIMIT[kind];
  const count = countPost(kind, preview);
  const level = count > limit ? "over" : count > limit * 0.9 ? "near" : "";
  const mark = level === "over" ? "✕ " : level === "near" ? "! " : "";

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
            const c = initial.collections[n];
            return [
              n,
              {
                ...c,
                post: form.modes[n],
                template: form.template,
                ...(kind === "fediverse"
                  ? { visibility: form.visibility }
                  : { linkCard: form.linkCard }),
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
        {kind === "fediverse" && (
          <label>
            Visibility
            <select
              className="ss-inp"
              value={form.visibility}
              onChange={(ev) => set({ visibility: ev.target.value as "public" | "unlisted" })}
            >
              <option value="public">Public</option>
              <option value="unlisted">Unlisted</option>
            </select>
          </label>
        )}
        {kind === "bluesky" && (
          <label className="ow-check">
            <input
              type="checkbox"
              checked={form.linkCard}
              onChange={(ev) => set({ linkCard: ev.target.checked })}
            />
            Attach a link card
          </label>
        )}
      </div>
      <fieldset className="ow-colls">
        <legend>Collections</legend>
        {names.map((n) => (
          <div key={n} className="ow-coll">
            <span>{n}</span>
            <select
              className="ss-inp"
              aria-label={`Cross-post ${n}`}
              value={form.modes[n]}
              onChange={(ev) =>
                set({ modes: { ...form.modes, [n]: ev.target.value as CrossColl["post"] } })
              }
            >
              <option value="off">Off</option>
              <option value="explicit">Ask on each publish</option>
              <option value="auto">Auto (posts on publish)</option>
            </select>
          </div>
        ))}
      </fieldset>
      <div className="ow-text">
        <label htmlFor={`ow-text-${kind}`}>Post text</label>
        <textarea
          id={`ow-text-${kind}`}
          className="ss-inp m"
          rows={3}
          value={form.template}
          onChange={(ev) => set({ template: ev.target.value })}
        />
        <small className="pr-muted">
          Use {"{title} {url} {summary} {tags}"}.{" "}
          {kind === "fediverse"
            ? "Each link counts as 23 characters."
            : "A link counts in full, as part of the text."}
        </small>
      </div>
      <div className={`ow-prev${level === "over" ? " over" : ""}`} aria-label="Preview">
        <span className="pr-muted">Preview, using the latest entry</span>
        <p>{preview}</p>
        <span role="status" className={`ow-cnt ${level}`}>{`${mark}${count} / ${limit}`}</span>
      </div>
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
