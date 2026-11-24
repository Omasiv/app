import { Button, Dialog, Notice, Select } from "@pressroom/components";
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
    <Dialog
      open
      onOpenChange={(o) => !o && onDone(false)}
      title={`Which object storage account uploads to ${where} on this device?`}
      actions={
        <>
          <Button onPress={() => onDone(false)}>Cancel</Button>
          {!adding && (
            <Button variant="primary" disabled={!chosen} onPress={() => void bind(chosen)}>
              Use this storage
            </Button>
          )}
        </>
      }
    >
      {list && list.length > 0 && !adding && (
        <>
          <Select
            label="Storage"
            value={chosen}
            onChange={setChosen}
            options={list.map((x) => ({ value: x.id, label: `${x.label} (${x.endpoint})` }))}
          />
          <Button variant="ghost" onPress={() => setAdding(true)}>
            Add new…
          </Button>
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
      {error && <Notice kind="error">{error}</Notice>}
    </Dialog>
  );
}
