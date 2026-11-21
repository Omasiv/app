import type { DeployStatus } from "./content";

export interface HealthSnapshot {
  rev: string;
  checkedAt: string;
  issues: number;
  truncated: boolean;
  skipped: number;
}
export interface DeploySnapshot {
  status: DeployStatus;
  checkedAt: string;
}
export interface SiteOverview {
  rev: string;
  draftCount: number;
  conflictCount: number;
  health: HealthSnapshot | null;
  deploy: DeploySnapshot | null;
}
export interface AddSiteRequest {
  operationId: string;
  repoUrl: string;
  branch: string;
  accountId: string;
  root: string;
  name?: string;
}
export interface CloneProgress {
  operationId: string;
  phase: string;
  siteId?: string;
}
