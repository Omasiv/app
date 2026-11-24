import { useEffect, useMemo, useState } from "react";
import {
  errorText,
  type Bridge,
  type Collection,
  type Field,
  type TermList,
} from "@pressroom/bridge";
import { Button, Notice } from "@pressroom/components";
import { PageHeader } from "../shell/PageHeader";
import { TermTable } from "./TermTable";
import { MergeDialog } from "./MergeDialog";

export interface TaxonomiesProps {
  bridge: Bridge;
  siteId: string;
  collections: Collection[];
  /** Changes after each background sync: the terms reload. */
  generation?: number;
  /** A rename or merge saved a draft. */
  onChanged?(): void;
  onOpenDrafts(): void;
}

const LOOKS_LIKE_A_TERM = /tag|categor|topic|series|keyword|genre|label/i;

/** Fields whose values are terms: lists of strings, and single strings that are named like a taxonomy. */
export const termFields = (c: Collection | undefined): Field[] =>
  (c?.fields ?? []).filter(
    (f) =>
      (f.type === "list" && (f.of ?? "string") === "string") ||
      (f.type === "string" && LOOKS_LIKE_A_TERM.test(f.name)),
  );

/** Tags, categories and other terms of a collection: see how often each is used, rename one or merge several. */
export function Taxonomies({
  bridge,
  siteId,
  collections,
  generation = 0,
  onChanged,
  onOpenDrafts,
}: TaxonomiesProps) {
  const withTerms = collections.filter((c) => termFields(c).length > 0);
  const [collectionName, setCollectionName] = useState(withTerms[0]?.name ?? "");
  const collection = withTerms.find((c) => c.name === collectionName) ?? withTerms[0];
  const fields = termFields(collection);
  // Start on the field a person expects to be the taxonomy.
  const [fieldName, setFieldName] = useState("");
  const field =
    fields.find((f) => f.name === fieldName) ??
    fields.find((f) => LOOKS_LIKE_A_TERM.test(f.name)) ??
    fields[0];

  const [list, setList] = useState<TermList | null>(null);
  const [error, setError] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [target, setTarget] = useState("");
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState("");
  const [search, setSearch] = useState("");

  useEffect(() => {
    if (!collection || !field) return;
    let live = true;
    setList(null);
    setError("");
    setSelected([]);
    setTarget("");
    setSearch("");
    bridge.listTerms(siteId, collection.name, field.name).then(
      (l) => live && setList(l),
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, collection?.name, field?.name, generation]);

  const mode: "rename" | "merge" =
    selected.length === 1 && !list?.terms.some((t) => t.value === target) ? "rename" : "merge";
  const others = useMemo(
    () => (list?.terms ?? []).filter((t) => !selected.includes(t.value)),
    [list, selected],
  );

  const shownTerms = useMemo(() => {
    const q = search.trim().toLowerCase();
    return (list?.terms ?? []).filter(
      (t) => !q || t.value.toLowerCase().includes(q) || selected.includes(t.value),
    );
  }, [list, search, selected]);

  const confirm = async (edit: { sources: string[]; target: string; base: string }) => {
    if (!collection || !field) return;
    setBusy(true);
    setError("");
    try {
      const body = { collection: collection.name, field: field.name, ...edit };
      if (mode === "rename") await bridge.renameTerm(siteId, body);
      else await bridge.mergeTerms(siteId, body);
      setDone(
        `${mode === "rename" ? "Renamed" : "Merged"} as a draft. Review and publish it from Drafts.`,
      );
      onChanged?.();
      setSelected([]);
      setTarget("");
      setList(await bridge.listTerms(siteId, collection.name, field.name));
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  if (!collection || !field) {
    return (
      <section aria-label="Taxonomies">
        <PageHeader title="Taxonomies" />
        <p className="pr-empty">
          No collection has a tags or category field yet. Add a list field in Settings &gt;
          Collections.
        </p>
      </section>
    );
  }
  return (
    <section aria-label="Taxonomies" className="pr-home">
      <PageHeader
        title="Taxonomies"
        info={
          list && (
            <span className="pr-header-note">
              {list.terms.length.toLocaleString("en-US")}{" "}
              {list.terms.length === 1 ? "term" : "terms"}
            </span>
          )
        }
      />
      <div className="pr-terms-bar">
        <input
          type="search"
          className="pr-terms-search"
          aria-label="Filter terms"
          placeholder="Filter terms"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
        {withTerms.length > 1 && (
          <label className="pr-pick">
            <span className="pr-pick-label">
              Collection · <b>{collection.label || collection.name}</b> ▾
            </span>
            <select
              aria-label="Collection"
              value={collection.name}
              onChange={(e) => {
                setCollectionName(e.target.value);
                setFieldName("");
              }}
            >
              {withTerms.map((c) => (
                <option key={c.name} value={c.name}>
                  {c.label || c.name}
                </option>
              ))}
            </select>
          </label>
        )}
        {fields.length > 1 && (
          <label className="pr-pick">
            <span className="pr-pick-label">
              Field · <b>{field.label || field.name}</b> ▾
            </span>
            <select
              aria-label="Field"
              value={field.name}
              onChange={(e) => setFieldName(e.target.value)}
            >
              {fields.map((f) => (
                <option key={f.name} value={f.name}>
                  {f.label || f.name}
                </option>
              ))}
            </select>
          </label>
        )}
      </div>
      {error && <Notice kind="error">{error}</Notice>}
      {done && (
        <p role="status" className="pr-status">
          {done}{" "}
          <Button variant="link" onPress={onOpenDrafts}>
            Open Drafts
          </Button>
        </p>
      )}
      {!list && !error && (
        <p role="status" className="pr-status">
          Loading terms…
        </p>
      )}
      {list && (
        <>
          {(list.incomplete || list.unreadable.length > 0) && (
            <p className="pr-warning">Some entries could not be read, so the counts may be low.</p>
          )}
          {list.terms.length === 0 ? (
            <p className="pr-empty">No terms yet in {field.label || field.name}.</p>
          ) : shownTerms.length === 0 ? (
            <p className="pr-empty">No term matches “{search}”.</p>
          ) : (
            <div className="pr-terms-wrap">
              <TermTable
                terms={shownTerms}
                selected={selected}
                onSelect={(v) => {
                  setSelected(v);
                  setTarget("");
                  setDone("");
                }}
              />
            </div>
          )}
          {selected.length > 0 && (
            <div className="pr-term-action" role="region" aria-label="Rename or merge">
              <div className="pr-term-action-head">
                <span>{selected.length} selected</span>
                <Button
                  variant="ghost"
                  size="small"
                  onPress={() => {
                    setSelected([]);
                    setTarget("");
                  }}
                >
                  Clear
                </Button>
              </div>
              <label className="pr-term-target">
                <span>
                  {selected.length === 1
                    ? "New name, or an existing term to merge into"
                    : "Merge into"}
                </span>
                <input
                  list="pr-term-targets"
                  value={target}
                  onChange={(e) => setTarget(e.target.value)}
                />
                <datalist id="pr-term-targets">
                  {others.map((t) => (
                    <option key={t.value} value={t.value} />
                  ))}
                </datalist>
              </label>
              {target.trim() && (
                <MergeDialog
                  terms={list.terms}
                  sources={selected}
                  target={target.trim()}
                  base={list.rev}
                  mode={mode}
                  incomplete={list.incomplete}
                  busy={busy}
                  onConfirm={(e) => void confirm(e)}
                />
              )}
            </div>
          )}
        </>
      )}
    </section>
  );
}
