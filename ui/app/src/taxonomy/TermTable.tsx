import { useState } from "react";
import type { TermCount } from "@pressroom/bridge";

interface TermTableProps {
  terms: TermCount[];
  selected: string[];
  onSelect(values: string[]): void;
}

export function TermTable({ terms, selected, onSelect }: TermTableProps) {
  const [sort, setSort] = useState<"term" | "count">("term");
  const rows = [...terms].sort((a, b) => (sort === "count" ? b.count - a.count : 0) || a.value.localeCompare(b.value));
  return (
    <table aria-label="Taxonomy terms">
      <thead>
        <tr>
          <th scope="col" aria-sort={sort === "term" ? "ascending" : "none"}>
            <button type="button" onClick={() => setSort("term")}>Term</button>
          </th>
          <th scope="col" aria-sort={sort === "count" ? "descending" : "none"}>
            <button type="button" onClick={() => setSort("count")}>Entries</button>
          </th>
          <th scope="col">Blocked</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((term) => (
          <tr key={term.value}>
            <th scope="row">
              <label>
                <input type="checkbox" checked={selected.includes(term.value)} onChange={(event) =>
                  onSelect(event.currentTarget.checked ? [...selected, term.value] : selected.filter((value) => value !== term.value))
                } />
                {term.value}
              </label>
            </th>
            <td>{term.count}</td>
            <td>{term.blocked.length}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
