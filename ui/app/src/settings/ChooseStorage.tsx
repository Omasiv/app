import { useEffect, useState } from "react";
import { errorText, type Bridge, type MediaTarget, type StorageIdentity } from "@pressroom/bridge";
import { StorageForm } from "./StorageForm";

/** Asks which storage identity an S3 media target uses on this device, or adds one, then binds it. */
export function ChooseStorage({
  bridge,
  siteId,
  media,
  onDone,
}: {
  bridge: Bridge;
  siteId: string;
  media: string;
  onDone(bound: boolean): void;
}) {
  const [list, setList] = useState<StorageIdentity[] | null>(null);
  const [target, setTarget] = useState<MediaTarget | undefined>();
  const [chosen, setChosen] = useState("");
  const [adding, setAdding] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let live = true;
    void Promise.all([bridge.listStorage(), bridge.mediaStatus(siteId)]).then(
      ([l, ts]) => {
        if (!live) return;
        setList(l);
        setChosen(l[0]?.id ?? "");
        setAdding(l.length === 0);
        setTarget(ts.find((t) => t.name === media));
      },
      (e) => setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, media]);

  const bind = async (id: string) => {
    setError("");
    try {
      await bridge.bindStorage(siteId, media, id);
      onDone(true);
    } catch (e) {
      setError(errorText(e));
    }
  };

  const where = target?.bucket ? `bucket “${target.bucket}”` : `media “${media}”`;
  return (
    <div role="dialog" aria-labelledby="pr-storage-title" className="pr-dialog">
      <p id="pr-storage-title">Which object storage account uploads to {where} on this device?</p>
      {list && list.length > 0 && !adding && (
        <>
          <label>
            Storage{" "}
            <select value={chosen} onChange={(ev) => setChosen(ev.target.value)}>
              {list.map((x) => (
                <option key={x.id} value={x.id}>
                  {x.label} ({x.endpoint})
                </option>
              ))}
            </select>
          </label>
          <button type="button" onClick={() => setAdding(true)}>
            Add new…
          </button>
        </>
      )}
      {adding && list && (
        <StorageForm
          bridge={bridge}
          endpoint={target?.endpoint ?? ""}
          onAdded={(x) => void bind(x.id)}
          onCancel={list.length ? () => setAdding(false) : undefined}
        />
      )}
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      <button type="button" onClick={() => onDone(false)}>
        Cancel
      </button>
      {!adding && (
        <button
          type="button"
          className="pr-primary"
          disabled={!chosen}
          onClick={() => void bind(chosen)}
        >
          Use this storage
        </button>
      )}
    </div>
  );
}
