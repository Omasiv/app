import { Badge, Button, Select, StatusBadge, TextField } from "@omasiv/components";
import { useEffect, useState } from "react";
import {
  errorText,
  type AddStorageRequest,
  type Bridge,
  type LiveCheck,
  type SiteSummary,
  type StorageIdentity,
  type StorageUpdate,
} from "@omasiv/bridge";
import { AccountRowView, siteNames, type AccountRow } from "./AccountSection";
import { AddDialog, AddMore, AddStep } from "./AddDialog";
import { ServicePage } from "./ServicePage";

const EMPTY_ADD: AddStorageRequest = {
  label: "",
  endpoint: "",
  region: "",
  accessKey: "",
  secret: "",
};

/**
 * Common S3-compatible providers. Picking one fills the endpoint and region; the user edits them
 * if their bucket is elsewhere. R2's endpoint needs the account ID, so it keeps a placeholder that
 * Add waits for.
 */
const PROVIDERS = {
  other: { label: "Other S3-compatible", endpoint: "", region: "" },
  r2: {
    label: "Cloudflare R2",
    endpoint: "https://<account>.r2.cloudflarestorage.com",
    region: "auto",
  },
  s3: { label: "Amazon S3", endpoint: "https://s3.us-east-1.amazonaws.com", region: "us-east-1" },
  b2: {
    label: "Backblaze B2",
    endpoint: "https://s3.us-west-004.backblazeb2.com",
    region: "us-west-004",
  },
  wasabi: {
    label: "Wasabi",
    endpoint: "https://s3.us-east-1.wasabisys.com",
    region: "us-east-1",
  },
} as const;
type ProviderID = keyof typeof PROVIDERS;
const PROVIDER_OPTIONS = (Object.keys(PROVIDERS) as ProviderID[]).map((id) => ({
  value: id,
  label: PROVIDERS[id].label,
}));

/** Object storage on this device: a list, an Add storage dialog, and an Edit dialog per storage. */
export function StorageIdentities({
  bridge,
  sites = [],
}: {
  bridge: Bridge;
  sites?: SiteSummary[];
}) {
  const [list, setList] = useState<StorageIdentity[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [loadError, setLoadError] = useState("");
  // Add: the dialog's fields and its own errors.
  const [adding, setAdding] = useState(false);
  const [addForm, setAddForm] = useState<AddStorageRequest>(EMPTY_ADD);
  const [addError, setAddError] = useState("");
  const [addBusy, setAddBusy] = useState(false);
  const [provider, setProvider] = useState<ProviderID>("other");
  // Edit: the storage being edited and its fields.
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
  const [confirm, setConfirm] = useState<string | null>(null);
  const [removeError, setRemoveError] = useState("");

  useEffect(() => {
    void bridge.listStorage().then(
      (l) => {
        setList(l);
        setLoaded(true);
      },
      (e) => {
        setLoadError(errorText(e));
        setLoaded(true);
      },
    );
  }, [bridge]);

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

  const openAdd = () => {
    setAddForm(EMPTY_ADD);
    setProvider("other");
    setAddError("");
    setAdding(true);
  };
  const pickProvider = (id: ProviderID) => {
    setProvider(id);
    if (id === "other") return;
    setAddForm((f) => ({
      ...f,
      endpoint: PROVIDERS[id].endpoint,
      region: PROVIDERS[id].region,
    }));
  };
  const submitAdd = async () => {
    setAddBusy(true);
    setAddError("");
    try {
      const x = await bridge.addStorage({
        ...addForm,
        ...(addForm.region?.trim() ? {} : { region: undefined }),
      });
      setList((l) => [...l, x]);
      setAdding(false);
    } catch (e) {
      setAddError(errorText(e));
    } finally {
      setAddBusy(false);
    }
  };
  const setAddField = (k: keyof AddStorageRequest) => (value: string) =>
    setAddForm((r) => ({ ...r, [k]: value }));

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
  const field = (k: keyof typeof form) => (value: string) => setForm((f) => ({ ...f, [k]: value }));

  const editing_ = editing === null ? null : (list.find((y) => y.id === editing) ?? null);
  // A placeholder left in the endpoint (e.g. <account>) is not an address yet.
  const endpointHasPlaceholder = /[<>]/.test(addForm.endpoint);
  const addReady = Boolean(
    addForm.label.trim() &&
    addForm.endpoint.trim() &&
    !endpointHasPlaceholder &&
    addForm.accessKey.trim() &&
    addForm.secret.trim(),
  );

  return (
    <>
      <ServicePage
        title="Object storage"
        help="S3-compatible buckets for large media. Secrets stay in the system keychain."
        addLabel="Add storage"
        onAdd={openAdd}
        emptyTitle="No object storage yet"
        emptyText="Add an S3-compatible bucket, such as Cloudflare R2 or Backblaze B2, to keep large media out of your repositories. Sites keep their images in their repository until you add one."
        count={list.length}
        loaded={loaded}
        error={loadError || undefined}
      >
        <ul className="pr-acct-list">
          {list.map((x) => (
            <AccountRowView
              key={x.id}
              row={rowOf(x)}
              pill={
                results[x.id] ? (
                  <StatusBadge state={results[x.id].ok ? "published" : "error"}>
                    {results[x.id].ok ? "Works" : "Failed"}
                  </StatusBadge>
                ) : undefined
              }
              actions={
                <Button aria-label={`Edit ${x.label}`} onPress={() => edit(x)}>
                  Edit
                </Button>
              }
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
      </ServicePage>

      <AddDialog
        open={adding}
        title="Add storage"
        description="S3-compatible storage for large media. The keys go to the system keychain."
        width={560}
        primaryLabel="Add storage"
        primaryDisabled={!addReady}
        busy={addBusy}
        error={addError || undefined}
        onSubmit={() => void submitAdd()}
        onClose={() => setAdding(false)}
      >
        <AddStep
          n={1}
          title="Where the bucket lives"
          done={!!addForm.endpoint.trim() && !endpointHasPlaceholder}
        >
          <Select
            label="Provider"
            value={provider}
            onChange={(v) => pickProvider(v as ProviderID)}
            options={PROVIDER_OPTIONS}
          />
          <TextField
            label="Label"
            value={addForm.label}
            onChange={setAddField("label")}
            placeholder="e.g. My R2"
          />
          <TextField
            label="Endpoint"
            value={addForm.endpoint}
            onChange={setAddField("endpoint")}
            placeholder="https://s3.example.com"
            help={
              endpointHasPlaceholder
                ? "Replace the <account> placeholder with your account ID."
                : "Filled in for the provider you pick. Change it if your bucket is elsewhere."
            }
          />
        </AddStep>
        <AddStep
          n={2}
          title="Paste the keys"
          done={!!addForm.accessKey.trim() && !!addForm.secret.trim()}
        >
          <TextField
            label="Access key"
            value={addForm.accessKey}
            onChange={setAddField("accessKey")}
            input={{ autoComplete: "off" }}
          />
          <TextField
            label="Secret"
            type="password"
            value={addForm.secret}
            onChange={setAddField("secret")}
            input={{ autoComplete: "off" }}
          />
        </AddStep>
        <AddMore summary="Region">
          <TextField
            label="Region"
            value={addForm.region ?? ""}
            onChange={setAddField("region")}
            placeholder="auto"
          />
        </AddMore>
      </AddDialog>

      <AddDialog
        open={editing_ !== null}
        title={editing_ ? `Edit ${editing_.label}` : "Edit storage"}
        description="Change the details. The keys are replaced only when you fill them in."
        primaryLabel="Save"
        error={error || undefined}
        onSubmit={() => editing_ && void save(editing_.id)}
        onClose={() => setEditing(null)}
      >
        {editing_ && (
          <>
            <TextField label="Label" value={form.label} onChange={field("label")} />
            <TextField label="Endpoint" value={form.endpoint} onChange={field("endpoint")} />
            <TextField label="Region" value={form.region} onChange={field("region")} />
            <TextField
              label="Bucket"
              value={bucket}
              onChange={setBucket}
              placeholder="to test the connection"
              input={{ autoComplete: "off" }}
            />
            {replacing ? (
              <>
                <TextField
                  label="New access key"
                  value={form.accessKey}
                  onChange={field("accessKey")}
                  placeholder="unchanged"
                  input={{ autoComplete: "off" }}
                />
                <TextField
                  label="New secret"
                  type="password"
                  value={form.secret}
                  onChange={field("secret")}
                  placeholder="unchanged"
                  input={{ autoComplete: "off" }}
                />
              </>
            ) : (
              <>
                <div className="pr-field-static">
                  <span>Access key ID</span>
                  <code>
                    {"••••••••"}
                    {editing_.accessKeyHint}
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
            <div className="pr-field-static">
              <span>Connection</span>
              {results[editing_.id] ? (
                <span className="pr-row-result">
                  <Badge
                    state={
                      results[editing_.id].ok
                        ? "published"
                        : results[editing_.id].detail === "Testing…"
                          ? "neutral"
                          : "error"
                    }
                  >
                    {results[editing_.id].ok
                      ? "Works"
                      : results[editing_.id].detail === "Testing…"
                        ? "Testing"
                        : "Failed"}
                  </Badge>
                  <span className="pr-sub-plain" role="status">
                    {results[editing_.id].detail}
                  </span>
                </span>
              ) : (
                <span className="pr-sub-plain">Not tested yet</span>
              )}
            </div>
            <Button
              disabled={busyTest || !bucket.trim()}
              aria-label={`Test connection ${editing_.label}`}
              onPress={() => void test(editing_.id)}
            >
              {results[editing_.id] ? "Test again" : "Test connection"}
            </Button>
          </>
        )}
      </AddDialog>
    </>
  );
}
