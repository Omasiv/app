import { Badge, Button, Notice, toast } from "@pressroom/components";
import { useState } from "react";
import { errorText, type Account, type Bridge, type SiteSummary } from "@pressroom/bridge";
import { defaultAccountId, usesText } from "./uses";

const initials = (s: string) => s.replace(/@.*/, "").slice(0, 2).toUpperCase();

/** Git sign-ins: label, avatar, commit author; remove; add through sign-in. */
export function GitIdentities({
  bridge,
  accounts,
  sites = [],
  onChanged,
  onAdd,
  identitiesOnly,
}: {
  bridge: Bridge;
  accounts: Account[];
  sites?: SiteSummary[];
  onChanged(accounts: Account[]): void;
  onAdd(): void;
  /** Only the name and email on commits: signing in and out is the GitHub section. */
  identitiesOnly?: boolean;
}) {
  const [editing, setEditing] = useState<string | null>(null);
  const [form, setForm] = useState({ label: "", authorName: "", authorEmail: "" });
  const [error, setError] = useState("");

  const edit = (a: Account) => {
    setEditing(a.id);
    setError("");
    setForm({ label: a.label, authorName: a.authorName ?? "", authorEmail: a.authorEmail ?? "" });
  };
  const save = async (id: string) => {
    setError("");
    try {
      const a = await bridge.updateAccount(id, form);
      onChanged(accounts.map((x) => (x.id === id ? a : x)));
      setEditing(null);
    } catch (e) {
      setError(errorText(e));
    }
  };
  const remove = async (id: string) => {
    setError("");
    try {
      await bridge.removeAccount(id);
      onChanged(accounts.filter((x) => x.id !== id));
    } catch (e) {
      toast({ title: errorText(e), kind: "error" });
    }
  };

  const defaultId = defaultAccountId(accounts, sites);
  return (
    <>
      <div className="pr-module pr-rows">
        {error && <Notice kind="error">{error}</Notice>}
        {accounts.length === 0 && <p className="pr-row-note pr-muted">No git sign-ins yet.</p>}
        <ul className="pr-identity-list">
          {accounts.map((a) => (
            <li key={a.id}>
              {a.avatarUrl ? (
                <img className="pr-avatar" src={a.avatarUrl} alt="" width={32} height={32} />
              ) : (
                <span className="pr-avatar" aria-hidden="true">
                  {initials(a.username || a.label)}
                </span>
              )}
              <span className="pr-row-main">
                <strong>
                  {a.label}
                  {identitiesOnly && a.id === defaultId && accounts.length > 0 && (
                    <Badge state="draft">Default</Badge>
                  )}
                </strong>
                <span className="pr-sub">
                  {a.username ? `${a.username} on ` : ""}
                  {a.host}
                </span>
                {(a.authorName || a.authorEmail) && (
                  <span className="pr-sub">
                    commits as {a.authorName} {a.authorEmail && `<${a.authorEmail}>`}
                  </span>
                )}
              </span>
              {identitiesOnly && editing !== a.id && (
                <span className="pr-uses">{usesText(a, accounts, sites, a.id === defaultId)}</span>
              )}
              {editing === a.id ? (
                <form
                  className="pr-row-form"
                  onSubmit={(ev) => {
                    ev.preventDefault();
                    void save(a.id);
                  }}
                  aria-label={`Edit ${a.label}`}
                >
                  <label>
                    Label{" "}
                    <input
                      value={form.label}
                      onChange={(ev) => setForm((f) => ({ ...f, label: ev.target.value }))}
                    />
                  </label>
                  <label>
                    Commit author name{" "}
                    <input
                      value={form.authorName}
                      onChange={(ev) => setForm((f) => ({ ...f, authorName: ev.target.value }))}
                      placeholder="host default"
                    />
                  </label>
                  <label>
                    Commit author email{" "}
                    <input
                      value={form.authorEmail}
                      onChange={(ev) => setForm((f) => ({ ...f, authorEmail: ev.target.value }))}
                      placeholder="host default"
                    />
                  </label>
                  <div className="pr-form-actions">
                    <Button onPress={() => setEditing(null)}>Cancel</Button>
                    <Button variant="primary" type="submit">
                      Save
                    </Button>
                  </div>
                </form>
              ) : (
                <>
                  <Button aria-label={`Edit ${a.label}`} onPress={() => edit(a)}>
                    Edit
                  </Button>
                  {!identitiesOnly && (
                    <Button
                      variant="dangerQuiet"
                      aria-label={`Remove ${a.label}`}
                      onPress={() => void remove(a.id)}
                    >
                      Remove
                    </Button>
                  )}
                </>
              )}
            </li>
          ))}
        </ul>
      </div>
      {!identitiesOnly && (
        <div className="pr-acct-add">
          <Button onPress={onAdd}>+ Add git sign-in…</Button>
        </div>
      )}
    </>
  );
}
