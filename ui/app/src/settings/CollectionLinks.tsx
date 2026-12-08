import type { Collection } from "@omasiv/bridge";
import type { CollectionLink } from "./collectionRefs";

/** "Projects → Series" for each link; the collection's own field is marked. */
export function CollectionLinks({
  links,
  collections,
  self,
}: {
  links: CollectionLink[];
  collections: Collection[];
  self: string;
}) {
  const label = (name: string) => {
    const c = collections.find((x) => x.name === name);
    return c?.label || name;
  };
  const fieldLabel = (l: CollectionLink) => {
    const f = collections
      .find((x) => x.name === l.collection)
      ?.fields.find((x) => x.name === l.field.split(".")[0]);
    return l.field.includes(".") ? l.field : f?.label || l.field;
  };
  return (
    <ul>
      {links.map((l) => (
        <li key={`${l.collection}.${l.field}`}>
          {label(l.collection)} → {fieldLabel(l)}
          {l.collection === self ? " (its own field)" : ""}
        </li>
      ))}
    </ul>
  );
}
