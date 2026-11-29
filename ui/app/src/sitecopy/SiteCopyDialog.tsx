import {
  Button,
  Checkbox,
  Dialog,
  Notice,
  Section,
  Select,
  TextArea,
  TextField,
} from "@pressroom/components";
import { EntryForm, MediaContext } from "@pressroom/forms";
import { useEffect, useMemo, useRef, useState } from "react";
import type {
  Bridge,
  Collection,
  DraftRef,
  Entry,
  SiteCopyResult,
  SiteCopyChoices,
  SiteSummary,
} from "@pressroom/bridge";
import { useSiteCopy } from "./useSiteCopy";
import { ChooseStorage } from "../settings/ChooseStorage";
import { useOnline } from "../sync";

export interface SiteCopyDialogProps {
  bridge: Bridge;
  sourceSiteId: string;
  sourceEntry: Entry;
  collections: Collection[];
  sites: SiteSummary[];
  preferences?: { get(key: string): string | null; set(key: string, value: string): void };
  onClose(): void;
  onCreated(destinationSiteId: string, draft: DraftRef, result?: SiteCopyResult): void;
  onConfigureMedia(siteId: string, collection: string, choices: Partial<SiteCopyChoices>): void;
  onAddSite(): void;
  initialDestination?: { siteId: string; collection: string };
  initialChoices?: Partial<SiteCopyChoices>;
  onPrepared?(): void;
}

const leaves = (
  fields: Collection["fields"],
  prefix: string[] = [],
): { path: string[]; field: Collection["fields"][number] }[] =>
  fields.flatMap((field) => {
    const path = [...prefix, field.name];
    return field.type === "object" && field.fields?.length
      ? leaves(field.fields, path)
      : [{ path, field }];
  });
const readPath = (root: Record<string, unknown>, path: string[]): unknown =>
  path.reduce<unknown>((value, key) => (value as Record<string, unknown> | undefined)?.[key], root);

export function SiteCopyDialog(props: SiteCopyDialogProps) {
  const {
    bridge,
    sourceSiteId,
    sourceEntry,
    sites,
    preferences,
    onClose,
    onCreated,
    onConfigureMedia,
    onAddSite,
    initialDestination,
    initialChoices,
    onPrepared,
  } = props;
  const state = useSiteCopy(bridge, preferences);
  const [destination, setDestination] = useState(initialDestination?.siteId ?? "");
  const [collection, setCollection] = useState(initialDestination?.collection ?? "");
  const [lastDestination, setLastDestination] = useState(initialDestination ?? null);
  const [schemas, setSchemas] = useState<Record<string, Collection[]>>({});
  const [schemaErrors, setSchemaErrors] = useState<Record<string, string>>({});
  const [bindingTarget, setBindingTarget] = useState("");
  const [sourceSnapshot, setSourceSnapshot] = useState(sourceEntry);
  const [refreshError, setRefreshError] = useState("");
  const [refreshing, setRefreshing] = useState(false);
  const online = useOnline();
  const resumed = useRef(false);
  const displayedFields = useRef<Record<string, unknown>>({});
  const refreshGeneration = useRef(0);
  const refreshLock = useRef(false);
  const source = useMemo(
    () => ({ siteId: sourceSiteId, entry: sourceSnapshot.ref, base: sourceSnapshot.base }),
    [sourceSiteId, sourceSnapshot],
  );
  useEffect(
    () => () => {
      refreshGeneration.current++;
      refreshLock.current = false;
    },
    [],
  );
  useEffect(() => {
    let live = true;
    void Promise.all(
      sites
        .filter((s) => s.id !== sourceSiteId)
        .map(async (s) => {
          try {
            const schema = await bridge.getSchema(s.id);
            if (live) setSchemas((all) => ({ ...all, [s.id]: schema.collections }));
          } catch {
            if (live) {
              setSchemas((all) => ({ ...all, [s.id]: [] }));
              setSchemaErrors((all) => ({
                ...all,
                [s.id]: "This site's schema could not be read.",
              }));
            }
          }
        }),
    );
    return () => {
      live = false;
    };
  }, [bridge, sites, sourceSiteId]);
  useEffect(() => {
    if (!initialDestination || !schemas[initialDestination.siteId] || resumed.current) return;
    resumed.current = true;
    void state.prepare(source, initialDestination, true, initialChoices).then((ready) => {
      if (ready) onPrepared?.();
    });
  }, [initialChoices, initialDestination, schemas, source, state.prepare]);
  useEffect(() => {
    if (state.review) displayedFields.current = state.review.fields;
  }, [state.review]);
  const plan = state.plan;
  const choices = state.choices;
  const change = (fn: (c: SiteCopyChoices) => SiteCopyChoices) => {
    if (choices) void state.update(fn(structuredClone(choices)));
  };
  const fieldOverrides = (fields: Record<string, unknown>) => {
    const baseline = displayedFields.current;
    const overrides = { ...(choices?.fields ?? {}) };
    for (const { path } of plan ? leaves(plan.destinationFields) : []) {
      const next = readPath(fields, path);
      const previous = readPath(baseline, path);
      if (JSON.stringify(next) !== JSON.stringify(previous)) overrides[path.join(".")] = next;
    }
    displayedFields.current = fields;
    return overrides;
  };
  const availableCollections = schemas[destination] ?? [];
  const handleDestination = (siteId: string) => {
    refreshGeneration.current++;
    refreshLock.current = false;
    setRefreshing(false);
    setDestination(siteId);
    setCollection("");
    setLastDestination(null);
    displayedFields.current = {};
    state.reset();
  };
  const create = async () => {
    const r = await state.create();
    if (r?.draft) onCreated(plan!.destination.siteId, r.draft, r);
  };
  const refreshPreparation = async () => {
    if (!lastDestination || refreshLock.current) return;
    const generation = ++refreshGeneration.current;
    const requestedDestination = lastDestination;
    refreshLock.current = true;
    setRefreshing(true);
    setRefreshError("");
    try {
      const latest = await bridge.getEntry(sourceSiteId, sourceSnapshot.ref);
      if (generation !== refreshGeneration.current) return;
      setSourceSnapshot(latest);
      const ready = await state.prepare(
        { siteId: sourceSiteId, entry: latest.ref, base: latest.base },
        requestedDestination,
        true,
      );
      if (generation !== refreshGeneration.current) return;
      if (!ready)
        setRefreshError(
          "The saved source changed again while refreshing. Refresh the preparation once more.",
        );
    } catch (error) {
      if (generation !== refreshGeneration.current) return;
      setRefreshError(String(error));
    } finally {
      if (generation === refreshGeneration.current) {
        refreshLock.current = false;
        setRefreshing(false);
      }
    }
  };

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !state.busy && !refreshing) {
          state.reset();
          onClose();
        }
      }}
      title="Copy to another site"
      width={720}
      restoreFocusOnClose={false}
    >
      <div className="pr-sitecopy">
        {state.pending && state.result && state.result.state !== "draft" && (
          <Notice kind="warn">
            <p>
              Copy operation {state.result.state}. The same operation will be checked when you
              retry.
            </p>
          </Notice>
        )}
        {state.pending && state.result?.state === "draft" && state.result.draft && (
          <Notice kind="success" title="A previous copy is ready">
            <Button
              onPress={() =>
                onCreated(state.pending!.destinationSiteId, state.result!.draft!, state.result!)
              }
            >
              Open recovered draft
            </Button>
          </Notice>
        )}
        {state.history.map((operation) => {
          const oldResult = state.historyResults[operation.operationId];
          return (
            <Notice
              key={operation.operationId}
              kind={oldResult?.state === "draft" ? "success" : "warn"}
              title="An earlier copy operation is saved"
            >
              {oldResult?.state === "draft" && oldResult.draft ? (
                <Button
                  onPress={() =>
                    onCreated(operation.destinationSiteId, oldResult.draft!, oldResult)
                  }
                >
                  Open recovered draft
                </Button>
              ) : (
                <>
                  <p>
                    {oldResult
                      ? `Earlier operation status: ${oldResult.state}.`
                      : "Earlier operation status is not available yet."}
                  </p>
                  <Button onPress={() => state.resumeOperation(operation.operationId)}>
                    Resume this operation
                  </Button>
                </>
              )}
            </Notice>
          );
        })}
        {state.newOperationNotice && (
          <Notice
            kind="warn"
            actions={<Button onPress={state.confirmNewOperation}>Start a new operation</Button>}
          >
            <p>
              The reviewed copy changed. Confirming starts a new operation; the earlier incomplete
              operation ID is preserved for recovery.
            </p>
          </Notice>
        )}
        <Section title="Destination">
          <Select
            label="Site"
            value={destination}
            disabled={state.busy}
            fill
            onChange={handleDestination}
          >
            <option value="">Choose a site</option>
            {sites
              .filter((s) => s.id !== sourceSiteId)
              .map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name ?? s.id}
                </option>
              ))}
          </Select>
          {sites.length < 2 && (
            <p>
              No other connected site is available. <Button onPress={onAddSite}>Add a site…</Button>
            </p>
          )}
          {destination && (
            <Select
              label="Collection"
              value={collection}
              disabled={state.busy}
              fill
              onChange={(c) => {
                refreshGeneration.current++;
                refreshLock.current = false;
                setRefreshing(false);
                setCollection(c);
                if (c) {
                  const next = { siteId: destination, collection: c };
                  setLastDestination(next);
                  void state.prepare(source, next);
                } else {
                  setLastDestination(null);
                  state.reset();
                }
              }}
            >
              <option value="">Choose a writable collection</option>
              {availableCollections.map((c) => (
                <option key={c.name} value={c.name}>
                  {c.label ?? c.name}
                </option>
              ))}
            </Select>
          )}
          {destination && schemas[destination]?.length === 0 && (
            <Notice kind="warn">
              <p>{schemaErrors[destination] ?? "This site has no writable collections."}</p>
            </Notice>
          )}
        </Section>
        {plan && choices && (
          <>
            <Section title="Fields">
              <p className="pr-path">Copying saved source revision {plan.sourceRev}</p>
              <TextField
                label="Destination slug"
                value={choices.slug}
                disabled={state.busy}
                onChange={(slug) => change((c) => ({ ...c, slug }))}
              />
              {plan.sourceFields.map((sf) => {
                const mapped = choices.mappings.find(
                  (m) => JSON.stringify(m.sourcePath) === JSON.stringify(sf.path),
                );
                const target = mapped?.destinationPath ?? [];
                const targets = leaves(plan.destinationFields).filter(
                  ({ field }) =>
                    field.type === sf.field.type ||
                    (field.type === "text" && sf.field.type === "string") ||
                    (field.type === "string" && sf.field.type === "text"),
                );
                return (
                  <div className="pr-sitecopy-map" key={sf.path.join(".")}>
                    <span>{sf.path.join(".")}</span>
                    <Select
                      label={`Map ${sf.path.join(".")}`}
                      value={target.length ? JSON.stringify(target) : ""}
                      disabled={state.busy}
                      onChange={(value) => {
                        const path = value ? (JSON.parse(value) as string[]) : [];
                        change((c) => {
                          const fields = { ...c.fields };
                          if (mapped) delete fields[mapped.destinationPath.join(".")];
                          if (path.length) delete fields[path.join(".")];
                          return {
                            ...c,
                            fields,
                            mappings: c.mappings
                              .filter(
                                (m) => JSON.stringify(m.sourcePath) !== JSON.stringify(sf.path),
                              )
                              .concat(
                                path.length ? [{ sourcePath: sf.path, destinationPath: path }] : [],
                              ),
                            omitted: path.length
                              ? c.omitted.filter(
                                  (p) => JSON.stringify(p) !== JSON.stringify(sf.path),
                                )
                              : [
                                  ...c.omitted.filter(
                                    (p) => JSON.stringify(p) !== JSON.stringify(sf.path),
                                  ),
                                  sf.path,
                                ],
                          };
                        });
                      }}
                    >
                      <option value="">Omit</option>
                      {targets.map(({ path, field }) => (
                        <option key={JSON.stringify(path)} value={JSON.stringify(path)}>
                          {field.label ?? path.join(" › ")}
                        </option>
                      ))}
                    </Select>
                  </div>
                );
              })}
              <MediaContext.Provider value={null}>
                <EntryForm
                  fields={plan.destinationFields}
                  values={state.review?.fields ?? displayedFields.current}
                  keys={Object.keys(choices.fields)}
                  readOnly={state.busy}
                  onChange={(fields) => change((c) => ({ ...c, fields: fieldOverrides(fields) }))}
                />
              </MediaContext.Provider>
              {plan.destinationFields.some((f) => f.name === "body") && (
                <TextArea
                  label="Source body preview"
                  value={sourceSnapshot.body}
                  readOnly
                  rows={5}
                />
              )}
              {plan.canonicalUrl && (
                <Select
                  label={`Attribute source URL: ${plan.canonicalUrl}`}
                  value={
                    choices.canonicalField.length ? JSON.stringify(choices.canonicalField) : ""
                  }
                  disabled={state.busy}
                  fill
                  onChange={(value) =>
                    change((c) => ({
                      ...c,
                      canonicalField: value ? (JSON.parse(value) as string[]) : [],
                    }))
                  }
                >
                  <option value="">Don't attribute the source</option>
                  {leaves(plan.destinationFields)
                    .filter(({ field }) => field.type === "string" || field.type === "text")
                    .map(({ path, field }) => (
                      <option key={JSON.stringify(path)} value={JSON.stringify(path)}>
                        {field.label ?? path.join(" › ")}
                      </option>
                    ))}
                </Select>
              )}
              {plan.diagnostics
                .filter((diagnostic) => diagnostic.severity === "warning")
                .map((warning) => (
                  <Checkbox
                    key={warning.id}
                    label={warning.message}
                    checked={choices.acknowledge.includes(warning.id)}
                    disabled={state.busy}
                    onChange={(checked) =>
                      change((c) => ({
                        ...c,
                        acknowledge: checked
                          ? [...c.acknowledge, warning.id]
                          : c.acknowledge.filter((id) => id !== warning.id),
                      }))
                    }
                  />
                ))}
            </Section>
            <Section title="Media">
              {!online && choices.media.some((choice) => choice.action === "copy") && (
                <Notice kind="warn">
                  <p>
                    Copying media needs a network connection. The destination draft itself stays
                    local.
                  </p>
                </Notice>
              )}
              <Select
                label="Media handling"
                value={choices.media[0]?.action ?? "keep"}
                disabled={state.busy}
                onChange={(value) =>
                  change((c) => ({
                    ...c,
                    media: c.media.map((m) => ({
                      ...m,
                      action: value as "keep" | "copy",
                    })),
                  }))
                }
              >
                <option value="keep">Keep source links</option>
                <option value="copy">Copy media</option>
              </Select>
              {plan.mediaGroups.map((g) => {
                const selected = choices.media.find((m) => m.groupId === g.id) ?? {
                  groupId: g.id,
                  action: "keep" as const,
                };
                const targets = g.eligibleTargets.filter((t) => t.storage === g.sourceStorage);
                return (
                  <div key={g.id} className="pr-sitecopy-media">
                    <strong>
                      {g.sourceStorage === "repo" ? "Repository media" : "Object storage"}
                      {g.sourceTarget ? ` · ${g.sourceTarget}` : ""}
                    </strong>
                    <Select
                      label={`${g.id} handling`}
                      value={selected.action}
                      disabled={state.busy}
                      onChange={(value) =>
                        change((c) => ({
                          ...c,
                          media: c.media.map((m) =>
                            m.groupId === g.id ? { ...m, action: value as "keep" | "copy" } : m,
                          ),
                        }))
                      }
                    >
                      <option value="keep">Keep links</option>
                      <option value="copy">Copy media</option>
                    </Select>
                    <Select
                      label={`${g.id} destination`}
                      value={selected.target ?? g.requiredDestinationTarget ?? ""}
                      disabled={state.busy}
                      onChange={(value) =>
                        change((c) => ({
                          ...c,
                          media: c.media.map((m) =>
                            m.groupId === g.id ? { ...m, target: value } : m,
                          ),
                        }))
                      }
                    >
                      <option value="">Choose eligible target</option>
                      {targets.map((t) => (
                        <option key={t.name} value={t.name}>
                          {t.name}
                          {t.bucket ? ` · ${t.bucket}` : ""} · {t.output || "public path"}
                        </option>
                      ))}
                    </Select>
                    {selected.action === "copy" && targets.length === 0 && (
                      <p>No eligible media destination is configured for this group.</p>
                    )}
                    <ul className="pr-sitecopy-assets">
                      {plan.assets
                        .filter((asset) => asset.groupIds.includes(g.id))
                        .map((asset) => (
                          <li key={asset.id}>
                            <code>{asset.reference}</code>
                            {asset.size ? ` · ${Math.ceil(asset.size / 1024)} KB` : ""}
                          </li>
                        ))}
                    </ul>
                    {selected.action === "copy" &&
                      targets.some(
                        (target) =>
                          target.name === selected.target &&
                          target.storage === "s3" &&
                          !target.boundTo,
                      ) && (
                        <Button
                          disabled={refreshing}
                          onPress={() => setBindingTarget(selected.target!)}
                        >
                          Choose storage account…
                        </Button>
                      )}
                  </div>
                );
              })}
              {plan.mediaGroups.some(
                (g) => !g.eligibleTargets.some((target) => target.storage === g.sourceStorage),
              ) && (
                <p>
                  Configure destination media before copying.{" "}
                  <Button
                    disabled={refreshing}
                    onPress={() =>
                      onConfigureMedia(destination, collection, {
                        slug: choices.slug,
                        mappings: choices.mappings,
                        omitted: choices.omitted,
                        media: choices.media,
                        canonicalField: choices.canonicalField,
                        acknowledge: choices.acknowledge,
                        fields: choices.fields,
                      })
                    }
                  >
                    Configure media…
                  </Button>
                </p>
              )}
              <p>
                {plan.assets.length} media reference(s); copy transfers happen only after Create
                draft.
              </p>
            </Section>
            <Section title="Review">
              {state.review && (
                <>
                  <p>
                    Draft path: <code>{state.review.path}</code>
                  </p>
                  {state.review.diagnostics.map((d) => (
                    <Notice key={d.id} kind={d.severity === "blocker" ? "error" : "warn"}>
                      <p>{d.message}</p>
                    </Notice>
                  ))}
                </>
              )}
            </Section>
          </>
        )}
        {state.error && (
          <Notice
            kind="error"
            actions={
              lastDestination && /stale|changed|conflict/i.test(state.error) ? (
                <Button disabled={state.busy} onPress={() => void refreshPreparation()}>
                  Refresh from saved source
                </Button>
              ) : undefined
            }
          >
            <p>{state.error}</p>
          </Notice>
        )}
        {refreshError && (
          <Notice
            kind="error"
            actions={
              lastDestination ? (
                <Button disabled={state.busy} onPress={() => void refreshPreparation()}>
                  Retry refresh
                </Button>
              ) : undefined
            }
          >
            <p>{refreshError}</p>
          </Notice>
        )}
        <div className="pr-sitecopy-actions">
          <Button onPress={onClose} disabled={state.busy}>
            Cancel
          </Button>
          <Button
            variant="primary"
            onPress={() => void create()}
            disabled={
              state.busy || refreshing || !state.review?.canCreate || state.newOperationNotice
            }
          >
            {state.busy ? "Reviewing…" : "Create draft"}
          </Button>
        </div>
      </div>
      {bindingTarget && (
        <ChooseStorage
          bridge={bridge}
          siteId={destination}
          media={bindingTarget}
          onDone={(bound) => {
            setBindingTarget("");
            if (bound && collection)
              void state.prepare(source, { siteId: destination, collection }, true);
          }}
        />
      )}
    </Dialog>
  );
}
