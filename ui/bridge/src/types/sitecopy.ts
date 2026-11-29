import type { DraftRef, EntryRef } from "./content";
import type { Field } from "./schema";
import type { MediaTarget } from "./media";

export interface SiteCopySource {
  siteId: string;
  entry: EntryRef;
  base: string;
}
export interface SiteCopyDestination {
  siteId: string;
  collection: string;
}
export interface SiteCopyMapping {
  sourcePath: string[];
  destinationPath: string[];
}
export interface SiteCopyMediaChoice {
  groupId: string;
  action: "keep" | "copy";
  target?: string;
}
export interface SiteCopyChoices {
  slug: string;
  mappings: SiteCopyMapping[];
  fields: Record<string, unknown>;
  omitted: string[][];
  media: SiteCopyMediaChoice[];
  canonicalField: string[];
  acknowledge: string[];
}
export interface SiteCopyPrepareRequest {
  source: SiteCopySource;
  destination: SiteCopyDestination;
}
export interface SiteCopySourceField {
  path: string[];
  field: Field;
  value?: unknown;
}
export interface SiteCopyMediaGroup {
  id: string;
  sourceStorage: "repo" | "s3";
  sourceTarget?: string;
  requiredDestinationTarget?: string;
  eligibleTargets: MediaTarget[];
}
export interface SiteCopyOccurrence {
  id: string;
  kind: string;
  start?: number;
  end?: number;
  fieldPath?: string[];
  reference: string;
  suffix?: string;
}
export interface SiteCopyAsset {
  id: string;
  groupIds: string[];
  reference: string;
  kind: string;
  sourcePath?: string;
  objectKey?: string;
  sourceTarget?: string;
  size?: number;
  publicUrl?: string;
  occurrences: SiteCopyOccurrence[];
}
export interface SiteCopyDiagnostic {
  id: string;
  severity: "blocker" | "warning";
  code: string;
  message: string;
  fieldPath?: string[];
  assetId?: string;
}
export interface SiteCopyPlan {
  source: SiteCopySource;
  destination: SiteCopyDestination;
  sourceRev: string;
  destinationRev: string;
  schemaDigest: string;
  token: string;
  sourceFields: SiteCopySourceField[];
  destinationFields: Field[];
  suggestedMappings: SiteCopyMapping[];
  initialFields: Record<string, unknown>;
  mediaGroups: SiteCopyMediaGroup[];
  assets: SiteCopyAsset[];
  canonicalUrl?: string;
  diagnostics: SiteCopyDiagnostic[];
}
export interface SiteCopyReviewRequest {
  plan: SiteCopyPlan;
  choices: SiteCopyChoices;
}
export interface SiteCopyReview {
  token: string;
  fields: Record<string, unknown>;
  body: string;
  path: string;
  mediaChoices: SiteCopyMediaChoice[];
  diagnostics: SiteCopyDiagnostic[];
  canCreate: boolean;
}
export interface SiteCopyCreateRequest {
  operationId: string;
  plan: SiteCopyPlan;
  choices: SiteCopyChoices;
  reviewToken: string;
}
export interface SiteCopyResult {
  operationId: string;
  state: "draft" | "published" | "deleted" | "unavailable" | "incomplete";
  draft?: DraftRef;
  copied: number;
  reused: number;
  diagnostics: SiteCopyDiagnostic[];
}
