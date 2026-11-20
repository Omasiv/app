import { useEffect, useState } from "react";
import { errorText, type Bridge, type LiveCheck, type SiteSummary, type StorageIdentity, type StorageUpdate } from "@pressroom/bridge";
import { StorageForm } from "./StorageForm";

/** Object storage accounts on this device: list, add, edit, remove. */
export function StorageIdentities({ bridge, sites = [] }: { bridge: Bridge; sites?: SiteSummary[] }) {
  const [list, setList] = useState<StorageIdentity[]>([]);
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<string | null>(null);
  const [form, setForm] = useState({ label: "", endpoint: "", region: "", accessKey: "", secret: "" });
  const [error, setError] = useState("");
  // The connection test: which storage is being tried, the bucket typed, and what came back.
  const [bucket, setBucket] = useState("");
  const [busyTest, setBusyTest] = useState(false);
  const [replacing, setReplacing] = useState(false);
  const [results, setResults] = useState<Record<string, LiveCheck>>({});
  const test = async (id: string) => {
    setBusyTest(true);
    setError("");
    try {
      setResults((r) => ({ ...r, [id]: { ok: false, url: "", detail: "Testing…" } }));
      const out = await bridge.checkStorage(id, bucket);
      setResults((r) => ({ ...r, [id]: out }));
    } catch (e) {
      setResults((r) => { const { [id]: _, ...rest } = r; return rest; });
      setError(errorText(e));
    } finally {
      setBusyTest(false);
    }
  };
  const usedBy = (id: string) => sites.filter((s) => Object.values(s.storageBindings ?? {}).includes(id)).map((s) => s.name).join(", ");

  useEffect(() => {
    void bridge.listStorage().then(setList, (e) => setError(errorText(e)));
  }, [bridge]);

  const edit = (x: StorageIdentity) => {
    setEditing(x.id);
    setReplacing(false);
    setBucket("");
    setError("");
    setForm({ label: x.label, endpoint: x.endpoint, region: x.region ?? "", accessKey: "", secret: "" });
  };
  const save = async (id: string) => {
    setError("");
    const u: StorageUpdate = { label: form.label, endpoint: form.endpoint, region: form.region };
    // Keys are replaced only when both are filled in.
    if (form.accessKey.trim() || form.secret.trim()) Object.assign(u, { accessKey: form.accessKey, secret: form.secret });
    try {
      const x = await bridge.updateStorage(id, u);
      setList((l) => l.map((y) => (y.id === id ? x : y)));
      setEditing(null);
    } catch (e) {
      setError(errorText(e));
    }
  };
  const remove = async (id: string) => {
    setError("");
    try {
      await bridge.removeStorage(id);
      setList((l) => l.filter((y) => y.id !== id));
    } catch (e) {
      setError(errorText(e));
    }
  };
  const field = (k: keyof typeof form) => (ev: React.ChangeEvent<HTMLInputElement>) => setForm((f) => ({ ...f, [k]: ev.target.value }));

  return (
    <div className="pr-module pr-rows">
      {error && <p role="alert" className="pr-error pr-row-note">{error}</p>}
      {list.length === 0 && !adding && <p className="pr-row-note pr-muted">No object storage yet. Sites can still keep images in their repository.</p>}
      <ul className="pr-identity-list">
        {list.map((x) => (
          <li key={x.id}>
            <span className="pr-row-main">
              <strong>{x.label}</strong>
              <span className="pr-sub">{x.endpoint}{x.accessKeyHint && ` · key …${x.accessKeyHint}`}</span>
            </span>
            {editing !== x.id && <span className="pr-uses">{usedBy(x.id) || "No sites"}</span>}
            {editing === x.id ? (
              <form className="pr-row-form" onSubmit={(ev) => { ev.preventDefault(); void save(x.id); }} aria-label={`Edit ${x.label}`}>
                <label>Label <input value={form.label} onChange={field("label")} /></label>
                <label>Endpoint <input value={form.endpoint} onChange={field("endpoint")} /></label>
                <label>Region <input value={form.region} onChange={field("region")} /></label>
                <label>Bucket <input value={bucket} onChange={(ev) => setBucket(ev.target.value)} placeholder="to test the connection" autoComplete="off" /></label>
                {replacing ? (
                  <>
                    <label>New access key <input value={form.accessKey} onChange={field("accessKey")} autoComplete="off" placeholder="unchanged" /></label>
                    <label>New secret <input type="password" value={form.secret} onChange={field("secret")} autoComplete="off" placeholder="unchanged" /></label>
                  </>
                ) : (
                  <>
                    <div className="pr-field-static"><span>Access key ID</span><code>{"••••••••"}{x.accessKeyHint}</code></div>
                    <div className="pr-field-static"><span>Secret key</span><span>In keychain · <button type="button" className="pr-link" onClick={() => setReplacing(true)}>Replace</button></span></div>
                  </>
                )}
                <div className="pr-field-static pr-form-wide">
                  <span>Connection</span>
                  {results[x.id]
                    ? <span className="pr-row-result"><span className={`pr-chip ${results[x.id].ok ? "pr-chip-ok" : results[x.id].detail === "Testing…" ? "pr-chip-quiet" : "pr-chip-bad"}`}>{results[x.id].ok ? "Works" : results[x.id].detail === "Testing…" ? "Testing" : "Failed"}</span><span className="pr-sub-plain" role="status">{results[x.id].detail}</span></span>
                    : <span className="pr-sub-plain">Not tested yet</span>}
                </div>
                <div className="pr-form-actions">
                  <button type="button" aria-label={`Test connection ${x.label}`} disabled={busyTest || !bucket.trim()} onClick={() => void test(x.id)}>{results[x.id] ? "Test again" : "Test connection"}</button>
                  <button type="button" onClick={() => setEditing(null)}>Cancel</button>
                  <button type="submit" className="pr-primary">Save</button>
                </div>
              </form>
            ) : (
              <>
                {results[x.id] && <span className={`pr-chip ${results[x.id].ok ? "pr-chip-ok" : "pr-chip-bad"}`}>{results[x.id].ok ? "Works" : "Failed"}</span>}
                <button type="button" onClick={() => edit(x)} aria-label={`Edit ${x.label}`}>Edit</button>
                <button type="button" onClick={() => void remove(x.id)} aria-label={`Remove ${x.label}`}>Remove</button>
              </>
            )}
          </li>
        ))}
      </ul>
      {adding
        ? <StorageForm bridge={bridge} onAdded={(x) => { setList((l) => [...l, x]); setAdding(false); }} onCancel={() => setAdding(false)} />
        : <button type="button" className="pr-add-row" onClick={() => setAdding(true)}>+ Add object storage…</button>}
    </div>
  );
}
