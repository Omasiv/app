import {
  Button,
  Checkbox,
  Dialog,
  Notice,
  Section,
  Segmented,
  PickList,
  Select,
  StepBars,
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

const STEPS = ["Destination", "Fields", "Media & review"] as const;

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
  const [step, setStep] = useState<0 | 1 | 2>(0);
  const [furthestVisitedStep, setFurthestVisitedStep] = useState<0 | 1 | 2>(0);
  const stepRef = useRef<HTMLDivElement>(null);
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
      if (ready) {
        setFurthestVisitedStep(2);
        setStep(2);
        onPrepared?.();
      }
    });
  }, [initialChoices, initialDestination, schemas, source, state.prepare]);
  useEffect(() => {
    const body = stepRef.current?.closest<HTMLElement>("[data-dialog-body]");
    body?.scrollTo?.(0, 0);
    const heading = stepRef.current?.querySelector<HTMLElement>("[data-sitecopy-panel] h3");
    heading?.setAttribute("tabindex", "-1");
    heading?.setAttribute("data-step-heading", "");
    heading?.focus();
  }, [step]);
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
    setStep(0);
    setFurthestVisitedStep(0);
    setCollection("");
    setLastDestination(null);
    displayedFields.current = {};
    state.reset();
  };
  const create = async () => {
    const r = await state.create();
    if (r?.draft) onCreated(plan!.destination.siteId, r.draft, r);
  };
  const canRevisit = Boolean(plan && choices) && !state.busy && !refreshing;
  const canAdvance = canRevisit && Boolean(state.review);
  const navigate = (next: 0 | 1 | 2) => {
    const revisiting = next <= furthestVisitedStep && canRevisit;
    const advancing = next === step + 1 && next === furthestVisitedStep + 1 && canAdvance;
    if (!state.busy && !refreshing && (next === 0 || revisiting || advancing)) {
      if (next === step + 1)
        setFurthestVisitedStep((furthest) => Math.max(furthest, next) as 0 | 1 | 2);
      setStep(next);
    }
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

  const reviewDiagnostics = state.review?.diagnostics ?? [];
  const fieldIssues = reviewDiagnostics
    .filter((d) => d.code === "fieldRule" && d.fieldPath?.length)
    .map((d) => ({
      field: d.fieldPath!.join("."),
      rule: "required" as const,
      message: d.message,
    }));
  const slugIssues = fieldIssues.filter((i) => i.field === "slug").map((i) => i.message);
  const generalDiagnostics = reviewDiagnostics.filter(
    (d) => !(d.code === "fieldRule" && d.fieldPath?.length) && !d.assetId,
  );
  const assetDiagnostics = (id: string) => reviewDiagnostics.filter((d) => d.assetId === id);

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
      titleHidden
      width={720}
      restoreFocusOnClose={false}
      initialFocus="heading"
      actions={
        <>
          <Button onPress={onClose} disabled={state.busy || refreshing}>
            Cancel
          </Button>
          {step > 0 && (
            <Button
              disabled={state.busy || refreshing}
              onPress={() => navigate((step - 1) as 0 | 1)}
            >
              Back
            </Button>
          )}
          {step < 2 && (
            <Button
              variant="primary"
              disabled={!canAdvance}
              onPress={() => navigate((step + 1) as 1 | 2)}
            >
              Next
            </Button>
          )}
          {step === 2 && (
            <Button
              variant="primary"
              onPress={() => void create()}
              disabled={
                state.busy || refreshing || !state.review?.canCreate || state.newOperationNotice
              }
            >
              {state.busy ? "Reviewing…" : "Create draft"}
            </Button>
          )}
        </>
      }
    >
      <div className="pr-sitecopy" ref={stepRef}>
        <StepBars steps={STEPS} at={step} />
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
        {step === 0 && (
          <div className="pr-sitecopy-panel" data-sitecopy-panel>
            <Section title="Where should this copy go?" flush>
              <PickList
                label="Sites"
                value={destination}
                disabled={state.busy}
                autoFocus
                items={sites
                  .filter((s) => s.id !== sourceSiteId)
                  .map((s) => ({ value: s.id, label: s.name ?? s.id }))}
                onChange={handleDestination}
              />
              {sites.length < 2 && (
                <p>
                  <Button onPress={onAddSite}>Add a site…</Button>
                </p>
              )}
              {destination && (
                <PickList
                  label="Collections"
                  value={collection}
                  disabled={state.busy}
                  empty="This site has no writable collections."
                  items={availableCollections.map((c) => ({
                    value: c.name,
                    label: c.label ?? c.name,
                  }))}
                  onChange={(c) => {
                    refreshGeneration.current++;
                    refreshLock.current = false;
                    setRefreshing(false);
                    setFurthestVisitedStep(0);
                    setStep(0);
                    setCollection(c);
                    if (c) {
                      const next = { siteId: destination, collection: c };
                      setLastDestination(next);
                      void state.prepare(source, next);
                    } else {
                      setStep(0);
                      setLastDestination(null);
                      state.reset();
                    }
                  }}
                />
              )}
              {destination && schemas[destination]?.length === 0 && (
                <Notice kind="warn">
                  <p>{schemaErrors[destination] ?? "This site has no writable collections."}</p>
                </Notice>
              )}
            </Section>
          </div>
        )}
        {step === 1 && plan && choices && (
          <div className="pr-sitecopy-panel" data-sitecopy-panel>
            <Section title="Review the fields" flush>
              <p className="pr-sitecopy-revision">
                Source revision · {plan.sourceRev.slice(0, 10)}
              </p>
              <TextField
                label="Destination slug"
                error={slugIssues[0]}
                value={choices.slug}
                disabled={state.busy}
                onChange={(slug) => change((c) => ({ ...c, slug }))}
              />
              <div className="pr-sitecopy-maps">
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
                      <Select
                        label={`${sf.path.join(".")} maps to`}
                        fill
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
                                  path.length
                                    ? [{ sourcePath: sf.path, destinationPath: path }]
                                    : [],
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
              </div>
              <MediaContext.Provider value={null}>
                <EntryForm
                  fields={plan.destinationFields}
                  values={state.review?.fields ?? displayedFields.current}
                  keys={Object.keys(choices.fields)}
                  issues={fieldIssues.filter((i) => i.field !== "slug")}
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
            </Section>
          </div>
        )}
        {step === 2 && plan && choices && (
          <div className="pr-sitecopy-panel" data-sitecopy-panel>
            <Section title="Media and final review" flush>
              {!online && choices.media.some((choice) => choice.action === "copy") && (
                <Notice kind="warn">
                  <p>
                    Copying media needs a network connection. The destination draft itself stays
                    local.
                  </p>
                </Notice>
              )}
              {plan.mediaGroups.length === 0 ? (
                <p className="pr-sitecopy-note">This entry has no media to copy.</p>
              ) : (
                <>
                  <p className="pr-sitecopy-note">
                    {plan.assets.length} media file{plan.assets.length === 1 ? "" : "s"} in{" "}
                    {plan.mediaGroups.length} location{plan.mediaGroups.length === 1 ? "" : "s"}.
                    Copies are transferred when you create the draft.
                  </p>
                  {plan.mediaGroups.length > 1 && (
                    <Segmented
                      compact
                      label="All media"
                      value={
                        choices.media.every((m) => m.action === "copy")
                          ? "copy"
                          : choices.media.every((m) => m.action === "keep")
                            ? "keep"
                            : "mixed"
                      }
                      disabled={state.busy}
                      options={[
                        { value: "keep", label: "Keep all links" },
                        { value: "copy", label: "Copy all" },
                      ]}
                      onChange={(value) =>
                        value !== "mixed" &&
                        change((c) => ({
                          ...c,
                          media: c.media.map((m) => ({ ...m, action: value })),
                        }))
                      }
                    />
                  )}
                </>
              )}
              {plan.mediaGroups.map((g) => {
                const selected = choices.media.find((m) => m.groupId === g.id) ?? {
                  groupId: g.id,
                  action: "keep" as const,
                };
                const targets = g.eligibleTargets.filter((t) => t.storage === g.sourceStorage);
                const assets = plan.assets.filter((asset) => asset.groupIds.includes(g.id));
                return (
                  <div key={g.id} className="pr-sitecopy-media">
                    <div className="pr-sitecopy-media-head">
                      <strong>
                        {g.sourceStorage === "repo" ? "Repository media" : "Object storage"}
                        {g.sourceTarget ? ` · ${g.sourceTarget}` : ""}
                      </strong>
                      <Segmented
                        compact
                        label={`${g.id} handling`}
                        value={selected.action}
                        disabled={state.busy}
                        options={[
                          { value: "keep", label: "Keep links" },
                          { value: "copy", label: "Copy media" },
                        ]}
                        onChange={(value) =>
                          change((c) => ({
                            ...c,
                            media: c.media.map((m) =>
                              m.groupId === g.id ? { ...m, action: value } : m,
                            ),
                          }))
                        }
                      />
                    </div>
                    {selected.action === "copy" && targets.length > 0 && (
                      <Select
                        label={`${g.id} destination`}
                        value={selected.target ?? g.requiredDestinationTarget ?? ""}
                        disabled={state.busy}
                        fill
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
                    )}
                    {selected.action === "copy" && targets.length === 0 && (
                      <Notice kind="warn">
                        <p>No eligible media destination is configured for this group.</p>
                      </Notice>
                    )}
                    <ul className="pr-sitecopy-assets">
                      {assets.map((asset) => (
                        <li key={asset.id}>
                          <span>
                            <code>{asset.reference}</code>
                            {asset.size ? <small>{Math.ceil(asset.size / 1024)} KB</small> : null}
                          </span>
                          {assetDiagnostics(asset.id).map((d) => (
                            <span
                              key={d.id}
                              className="pr-sitecopy-asset-issue"
                              data-severity={d.severity}
                              role="alert"
                            >
                              {d.message}
                            </span>
                          ))}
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
                <p className="pr-sitecopy-note">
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
            </Section>
            <Section title="Review" flush>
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
              {state.review && (
                <>
                  <p>
                    Draft path: <code>{state.review.path}</code>
                  </p>
                  {generalDiagnostics.map((d) => (
                    <Notice key={d.id} kind={d.severity === "blocker" ? "error" : "warn"}>
                      <p>{d.message}</p>
                    </Notice>
                  ))}
                </>
              )}
            </Section>
          </div>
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
