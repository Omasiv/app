import { useState } from "react";
import type { TermCount } from "@pressroom/bridge";

interface TermTableProps {
  terms: TermCount[];
  selected: string[];
  onSelect(values: string[]): void;
}

export function TermTable({ terms, selected, onSelect }: TermTableProps) {
  const [sort, setSort] = useState<"term" | "count">("term");
  const rows = [...terms].sort(
    (a, b) => (sort === "count" ? b.count - a.count : 0) || a.value.localeCompare(b.value),
  );
  return (
    <table aria-label="Taxonomy terms" className="pr-terms">
      <thead>
        <tr>
          <th scope="col" aria-sort={sort === "term" ? "ascending" : "none"}>
            <button type="button" className="pr-sort" onClick={() => setSort("term")}>
              Term
              {sort === "term" && <span aria-hidden="true">↑</span>}
            </button>
          </th>
          <th
            scope="col"
            className="pr-terms-num"
            aria-sort={sort === "count" ? "descending" : "none"}
          >
            <button type="button" className="pr-sort" onClick={() => setSort("count")}>
              {sort === "count" && <span aria-hidden="true">↓</span>}
              Entries
            </button>
          </th>
          <th scope="col" className="pr-terms-num">
            Blocked
          </th>
        </tr>
      </thead>
      <tbody>
        {rows.map((term) => (
          <tr key={term.value} data-selected={selected.includes(term.value) || undefined}>
            <th scope="row">
              <label>
                <input
                  type="checkbox"
                  checked={selected.includes(term.value)}
                  onChange={(event) =>
                    onSelect(
                      event.currentTarget.checked
                        ? [...selected, term.value]
                        : selected.filter((value) => value !== term.value),
                    )
                  }
                />
                {term.value}
              </label>
            </th>
            <td className="pr-terms-num">{term.count}</td>
            <td className="pr-terms-num pr-terms-blocked">{term.blocked.length || "—"}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
