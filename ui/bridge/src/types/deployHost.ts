/** The hosting project a site deploys to, for build status and logs (this device only). */
export interface DeployHostLink {
  host: "cloudflare-pages";
  accountId: string;
  accountName?: string;
  project: string;
  /** "pages" (default) or "worker" (Workers Builds). */
  kind?: "pages" | "worker";
  tag?: string;
  domain?: string;
}

export interface DeployHostInfo {
  /** A token is saved on this device (one for all sites). */
  hasToken: boolean;
  link?: DeployHostLink;
}

export interface DeployHostProject {
  accountId: string;
  accountName: string;
  project: string;
  domain: string;
  /** "github", "gitlab", or "" for direct upload. */
  source: string;
  kind: "pages" | "worker";
  tag?: string;
}

/** The tail of a deployment's build log. */
export interface DeployLog {
  lines: string[];
  total: number;
  truncated: boolean;
  url?: string;
}
