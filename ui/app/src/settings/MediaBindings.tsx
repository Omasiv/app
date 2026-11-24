import { toast } from "@pressroom/components";
import { useCallback, useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type MediaTarget,
  type SiteSummary,
  type StorageIdentity,
} from "@pressroom/bridge";
import { StorageForm } from "./StorageForm";
import { Card, Chip, Note, Row, Sec } from "./ss";
import { Skeleton } from "../loading";

/** Settings > Media: which storage account each of the site's S3 media targets uses, on this device. */
export function MediaBindings({
  bridge,
  site,
  onChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
}) {
  const [targets, setTargets] = useState<MediaTarget[] | null>(null);
  const [storage, setStorage] = useState<StorageIdentity[]>([]);
  const [adding, setAdding] = useState<string | null>(null);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const [t, s] = await Promise.all([bridge.mediaStatus(site.id), bridge.listStorage()]);
      setTargets(t);
      setStorage(s);
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, site.id]);
  useEffect(() => {
    void load();
  }, [load]);

  const bind = async (media: string, id: string) => {
    setError("");
    try {
      await bridge.bindStorage(site.id, media, id);
      await load();
      onChanged();
    } catch (e) {
      toast({ title: errorText(e), kind: "error" });
    }
  };

  return (
    <>
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      <Sec
        title="Storage for media targets"
        desc="Which storage account each S3 target in the site's config uses. Chosen on this device."
      >
        <Card>
          {targets === null && (
            <Row>
              <Skeleton w="40%" h={11} />
            </Row>
          )}
          {targets?.length === 0 && (
            <Row>
              <span className="pr-muted">This site's config names no media folder.</span>
            </Row>
          )}
          {targets?.map((t) => (
            <div key={t.name}>
              <Row
                sub={
                  t.storage === "repo" ? (
                    <>
                      Repository folder <span className="ss-mono">{t.input}</span>
                    </>
                  ) : (
                    <>
                      S3 bucket <span className="ss-mono">{t.bucket}</span>
                      {t.endpoint && (
                        <>
                          {" "}
                          on <span className="ss-mono">{t.endpoint}</span>
                        </>
                      )}
                    </>
                  )
                }
                action={
                  t.storage === "s3" && (
                    <label className="ss-field-col">
                      Storage for {t.name}
                      <select
                        className="ss-inp"
                        value={t.boundTo ?? ""}
                        onChange={(ev) => {
                          if (ev.target.value === "+") setAdding(t.name);
                          else void bind(t.name, ev.target.value);
                        }}
                      >
                        <option value="">Not chosen</option>
                        {storage.map((x) => (
                          <option key={x.id} value={x.id}>
                            {x.label}
                          </option>
                        ))}
                        <option value="+">Add new…</option>
                      </select>
                    </label>
                  )
                }
              >
                <b>{t.name}</b> {t.default && <Chip tone="b">Default</Chip>}{" "}
                {t.storage === "repo" && t.inferred && <Chip tone="a">Guessed</Chip>}
              </Row>
              {adding === t.name && (
                <div className="ss-inline-form">
                  <StorageForm
                    bridge={bridge}
                    endpoint={t.endpoint ?? ""}
                    onAdded={(x) => {
                      setAdding(null);
                      void bind(t.name, x.id);
                    }}
                    onCancel={() => setAdding(null)}
                  />
                </div>
              )}
            </div>
          ))}
        </Card>
      </Sec>
    </>
  );
}
