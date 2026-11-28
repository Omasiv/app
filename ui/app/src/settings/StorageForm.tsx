import { Button, Notice, TextField } from "@pressroom/components";
import { useState } from "react";
import {
  errorText,
  type AddStorageRequest,
  type Bridge,
  type StorageIdentity,
} from "@pressroom/bridge";

/** Fields for a new storage identity; the keys go to the keychain. */
export function StorageForm({
  bridge,
  endpoint = "",
  onAdded,
  onCancel,
}: {
  bridge: Bridge;
  /** Prefilled endpoint, e.g. the one a site's config names. */
  endpoint?: string;
  onAdded(x: StorageIdentity): void;
  onCancel?(): void;
}) {
  const [req, setReq] = useState<AddStorageRequest>({
    label: "",
    endpoint,
    region: "",
    accessKey: "",
    secret: "",
  });
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k: keyof AddStorageRequest) => (value: string) =>
    setReq((r) => ({ ...r, [k]: value }));
  const ready =
    req.label.trim() && req.endpoint.trim() && req.accessKey.trim() && req.secret.trim();

  const submit = async () => {
    setBusy(true);
    setError("");
    try {
      onAdded(
        await bridge.addStorage({ ...req, ...(req.region?.trim() ? {} : { region: undefined }) }),
      );
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <fieldset className="pr-storage-form pr-row-form">
      <legend>New object storage</legend>
      <TextField
        label="Label"
        value={req.label}
        onChange={set("label")}
        placeholder="My R2 account"
      />
      <TextField
        label="Endpoint"
        value={req.endpoint}
        onChange={set("endpoint")}
        placeholder="https://<account>.r2.cloudflarestorage.com"
      />
      <TextField
        label="Region"
        value={req.region ?? ""}
        onChange={set("region")}
        placeholder="auto, us-east-1…"
      />
      <TextField
        label="Access key"
        value={req.accessKey}
        onChange={set("accessKey")}
        input={{ autoComplete: "off" }}
      />
      <TextField
        label="Secret"
        type="password"
        value={req.secret}
        onChange={set("secret")}
        input={{ autoComplete: "off" }}
      />
      {error && <Notice kind="error">{error}</Notice>}
      <div className="pr-form-actions">
        {onCancel && <Button onPress={onCancel}>Cancel</Button>}
        <Button variant="primary" disabled={!ready || busy} onPress={() => void submit()}>
          Add storage
        </Button>
      </div>
    </fieldset>
  );
}
