import { useState } from "react";
import { errorText, type Account, type Bridge } from "@pressroom/bridge";

const initials = (s: string) => s.replace(/@.*/, "").slice(0, 2).toUpperCase();

/** Who the app is signed in as: one row each, with sign out, and a way to add another. */
export function GithubAccounts({ bridge, accounts, onChanged, onAdd }: {
  bridge: Bridge;
  accounts: Account[];
  onChanged(accounts: Account[]): void;
  onAdd(): void;
}) {
  const [error, setError] = useState("");
  const signOut = async (id: string) => {
    setError("");
    try {
      await bridge.removeAccount(id);
      onChanged(accounts.filter((x) => x.id !== id));
    } catch (e) {
      setError(errorText(e));
    }
  };
  return (
    <div className="pr-module pr-rows">
      {error && <p role="alert" className="pr-error">{error}</p>}
      {accounts.length === 0 && <p className="pr-row pr-muted">No accounts yet.</p>}
      {accounts.map((a) => (
        <div key={a.id} className="pr-row-item">
          {a.avatarUrl
            ? <img className="pr-avatar pr-avatar-md" src={a.avatarUrl} alt="" width={32} height={32} />
            : <span className="pr-avatar pr-avatar-md" aria-hidden="true">{initials(a.username || a.label)}</span>}
          <span className="pr-row-main">
            <b>{a.label}</b>
            <span className="pr-muted">{a.username ? `${a.username} on ` : ""}{a.host}</span>
          </span>
          <span className="pr-chip pr-chip-ok">{a.auth === "github-app" ? "Signed in" : "Token"}</span>
          <button type="button" className="pr-ghost" aria-label={`Sign out ${a.label}`} onClick={() => void signOut(a.id)}>Sign out</button>
        </div>
      ))}
      <button type="button" className="pr-add-row" onClick={onAdd}>+ Add GitHub account</button>
    </div>
  );
}
