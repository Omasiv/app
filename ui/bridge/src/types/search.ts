import type { EntryRef } from "./content";
import type { SiteSummary } from "./sites";
import type { SiteOverview } from "./overview";

export interface ActivityItem {
  id: string;
  siteId: string;
  at: string;
  kind: string;
  entry?: EntryRef;
  draft?: string;
  files?: number;
}
export interface ActivityQuery {
  siteId?: string;
  cursor?: string;
  limit?: number;
}
export interface ActivityPage {
  items: ActivityItem[];
  nextCursor?: string;
  available: boolean;
}
export interface SiteStats {
  site: SiteSummary;
  overview: SiteOverview | null;
  unavailable?: string;
}
export interface SiteStatsPage {
  sites: SiteStats[];
}
export interface SearchQuery {
  text: string;
  siteId?: string;
  kinds?: ("site" | "entry" | "tag")[];
  limit?: number;
}
export interface SearchHit {
  siteId: string;
  kind: "site" | "entry" | "tag";
  title: string;
  draft?: boolean;
  snippet?: string;
  entry?: EntryRef;
  collection?: string;
  field?: string;
}
export interface SearchCoverage {
  siteId: string;
  complete: boolean;
  skipped: number;
  reason?: string;
}
export interface SearchPage {
  hits: SearchHit[];
  coverage: SearchCoverage[];
}
