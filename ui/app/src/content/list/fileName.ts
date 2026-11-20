import type { EntrySummary } from "@pressroom/bridge";

/** The name an entry's file has, as written (a bundle's index file is named by its folder). */
export function fileName(e: EntrySummary): string {
  const name = e.ref.path.split("/").pop() ?? e.slug;
  return /^(index|_index)\.[a-z]+$/i.test(name) ? e.slug : name;
}
