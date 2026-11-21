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
  const set = (k: keyof AddStorageRequest) => (ev: React.ChangeEvent<HTMLInputElement>) =>
    setReq((r) => ({ ...r, [k]: ev.target.value }));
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
      <label>
        Label <input value={req.label} onChange={set("label")} placeholder="My R2 account" />
      </label>
      <label>
        Endpoint{" "}
        <input
          value={req.endpoint}
          onChange={set("endpoint")}
          placeholder="https://<account>.r2.cloudflarestorage.com"
        />
      </label>
      <label>
        Region <input value={req.region} onChange={set("region")} placeholder="auto, us-east-1…" />
      </label>
      <label>
        Access key <input value={req.accessKey} onChange={set("accessKey")} autoComplete="off" />
      </label>
      <label>
        Secret{" "}
        <input type="password" value={req.secret} onChange={set("secret")} autoComplete="off" />
      </label>
      {error && (
        <p role="alert" className="pr-error pr-form-wide">
          {error}
        </p>
      )}
      <div className="pr-form-actions">
        {onCancel && (
          <button type="button" onClick={onCancel}>
            Cancel
          </button>
        )}
        <button
          type="button"
          className="pr-primary"
          disabled={!ready || busy}
          onClick={() => void submit()}
        >
          Add storage
        </button>
      </div>
    </fieldset>
  );
}
