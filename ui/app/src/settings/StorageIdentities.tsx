import { Badge, Button, Notice, StatusBadge } from "@pressroom/components";
import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type LiveCheck,
  type SiteSummary,
  type StorageIdentity,
  type StorageUpdate,
} from "@pressroom/bridge";
import { StorageForm } from "./StorageForm";
import { AccountRowView, siteNames, type AccountRow } from "./AccountSection";

/** Object storage accounts on this device: list, add, edit, remove. */
export function StorageIdentities({
  bridge,
  sites = [],
}: {
  bridge: Bridge;
  sites?: SiteSummary[];
}) {
  const [list, setList] = useState<StorageIdentity[]>([]);
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<string | null>(null);
  const [form, setForm] = useState({
    label: "",
    endpoint: "",
    region: "",
    accessKey: "",
    secret: "",
  });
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
      setResults((r) => {
        const { [id]: _, ...rest } = r;
        return rest;
      });
      setError(errorText(e));
    } finally {
      setBusyTest(false);
    }
  };
  const [confirm, setConfirm] = useState<string | null>(null);

  useEffect(() => {
    void bridge.listStorage().then(setList, (e) => setError(errorText(e)));
  }, [bridge]);

  const rowOf = (x: StorageIdentity): AccountRow => {
    let host = x.endpoint;
    try {
      host = new URL(x.endpoint).host;
    } catch {
      /* keep the text as typed */
    }
    const users = sites
      .filter((s) => Object.values(s.storageBindings ?? {}).includes(x.id))
      .map((s) => ({ id: s.id, name: s.name }));
    return {
      id: x.id,
      name: x.label,
      avatar: "S3",
      sites: users,
      sub: [host, `${x.region ? `Region ${x.region} · ` : ""}Key ending ${x.accessKeyHint}`],
      blocked: {
        text: `${siteNames(users)} ${users.length === 1 ? "uses" : "use"} this storage.`,
        help: "Pick another storage in each site's Settings > Media first, then you can remove it.",
      },
      keeps: "You can add it again later. Nothing in the bucket is deleted.",
    };
  };

  const edit = (x: StorageIdentity) => {
    setEditing(x.id);
    setReplacing(false);
    setBucket("");
    setError("");
    setForm({
      label: x.label,
      endpoint: x.endpoint,
      region: x.region ?? "",
      accessKey: "",
      secret: "",
    });
  };
  const save = async (id: string) => {
    setError("");
    const u: StorageUpdate = { label: form.label, endpoint: form.endpoint, region: form.region };
    // Keys are replaced only when both are filled in.
    if (form.accessKey.trim() || form.secret.trim())
      Object.assign(u, { accessKey: form.accessKey, secret: form.secret });
    try {
      const x = await bridge.updateStorage(id, u);
      setList((l) => l.map((y) => (y.id === id ? x : y)));
      setEditing(null);
    } catch (e) {
      setError(errorText(e));
    }
  };
  const [removeError, setRemoveError] = useState("");
  const remove = async (id: string) => {
    setRemoveError("");
    try {
      await bridge.removeStorage(id);
      setList((l) => l.filter((y) => y.id !== id));
      setConfirm(null);
    } catch (e) {
      setRemoveError(errorText(e));
    }
  };
  const field = (k: keyof typeof form) => (ev: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => ({ ...f, [k]: ev.target.value }));

  const editForm = (x: StorageIdentity) => (
    <form
      className="pr-row-form pr-acct-edit"
      onSubmit={(ev) => {
        ev.preventDefault();
        void save(x.id);
      }}
      aria-label={`Edit ${x.label}`}
    >
      <label>
        Label <input value={form.label} onChange={field("label")} />
      </label>
      <label>
        Endpoint <input value={form.endpoint} onChange={field("endpoint")} />
      </label>
      <label>
        Region <input value={form.region} onChange={field("region")} />
      </label>
      <label>
        Bucket{" "}
        <input
          value={bucket}
          onChange={(ev) => setBucket(ev.target.value)}
          placeholder="to test the connection"
          autoComplete="off"
        />
      </label>
      {replacing ? (
        <>
          <label>
            New access key{" "}
            <input
              value={form.accessKey}
              onChange={field("accessKey")}
              autoComplete="off"
              placeholder="unchanged"
            />
          </label>
          <label>
            New secret{" "}
            <input
              type="password"
              value={form.secret}
              onChange={field("secret")}
              autoComplete="off"
              placeholder="unchanged"
            />
          </label>
        </>
      ) : (
        <>
          <div className="pr-field-static">
            <span>Access key ID</span>
            <code>
              {"••••••••"}
              {x.accessKeyHint}
            </code>
          </div>
          <div className="pr-field-static">
            <span>Secret key</span>
            <span>
              In keychain ·{" "}
              <Button variant="link" onPress={() => setReplacing(true)}>
                Replace
              </Button>
            </span>
          </div>
        </>
      )}
      <div className="pr-field-static pr-form-wide">
        <span>Connection</span>
        {results[x.id] ? (
          <span className="pr-row-result">
            <Badge
              state={
                results[x.id].ok
                  ? "published"
                  : results[x.id].detail === "Testing…"
                    ? "neutral"
                    : "error"
              }
            >
              {results[x.id].ok
                ? "Works"
                : results[x.id].detail === "Testing…"
                  ? "Testing"
                  : "Failed"}
            </Badge>
            <span className="pr-sub-plain" role="status">
              {results[x.id].detail}
            </span>
          </span>
        ) : (
          <span className="pr-sub-plain">Not tested yet</span>
        )}
      </div>
      <div className="pr-form-actions">
        <Button
          disabled={busyTest || !bucket.trim()}
          aria-label={`Test connection ${x.label}`}
          onPress={() => void test(x.id)}
        >
          {results[x.id] ? "Test again" : "Test connection"}
        </Button>
        <Button onPress={() => setEditing(null)}>Cancel</Button>
        <Button variant="primary" type="submit">
          Save
        </Button>
      </div>
    </form>
  );

  const empty = list.length === 0;
  return (
    <>
      <div className="pr-module pr-acct">
        {error && <Notice kind="error">{error}</Notice>}
        {!empty && (
          <ul className="pr-acct-list">
            {list.map((x) => (
              <AccountRowView
                key={x.id}
                row={rowOf(x)}
                pill={
                  editing !== x.id && results[x.id] ? (
                    <StatusBadge state={results[x.id].ok ? "published" : "error"}>
                      {results[x.id].ok ? "Works" : "Failed"}
                    </StatusBadge>
                  ) : undefined
                }
                actions={
                  editing !== x.id ? (
                    <Button aria-label={`Edit ${x.label}`} onPress={() => edit(x)}>
                      Edit
                    </Button>
                  ) : undefined
                }
                below={editing === x.id ? editForm(x) : undefined}
                confirming={confirm === x.id}
                removeError={removeError}
                onAskRemove={() => {
                  setConfirm(x.id);
                  setRemoveError("");
                }}
                onCancelRemove={() => setConfirm(null)}
                onConfirmRemove={() => void remove(x.id)}
              />
            ))}
          </ul>
        )}
        {(empty || adding) && (
          <div className="pr-acct-foot">
            {empty && (
              <p className="pr-muted">
                No object storage yet. Sites can still keep images in their repository.
              </p>
            )}
            <StorageForm
              bridge={bridge}
              onAdded={(x) => {
                setList((l) => [...l, x]);
                setAdding(false);
              }}
              onCancel={empty ? undefined : () => setAdding(false)}
            />
          </div>
        )}
      </div>
      {!empty && !adding && (
        <div className="pr-acct-add">
          <Button onPress={() => setAdding(true)}>Add a bucket</Button>
        </div>
      )}
    </>
  );
}
