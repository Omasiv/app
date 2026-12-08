import type { Collection, Field } from "@omasiv/bridge";

export interface CollectionLink {
  collection: string;
  field: string;
}

function walk(fields: Field[], name: string, prefix: string, out: string[]) {
  for (const f of fields) {
    const path = prefix + f.name;
    if ((f.type === "relation" || (f.type === "list" && f.of === "relation")) && f.to === name) {
      out.push(path);
    }
    if (f.fields) walk(f.fields, name, `${path}.`, out);
  }
}

/** The relation fields (including list items and object sub-fields) whose target is `name`. A collection's own fields are included. */
export function linkedFrom(name: string, list: Collection[]): CollectionLink[] {
  const out: CollectionLink[] = [];
  for (const c of list) {
    const paths: string[] = [];
    walk(c.fields, name, "", paths);
    for (const field of paths) out.push({ collection: c.name, field });
  }
  return out;
}
