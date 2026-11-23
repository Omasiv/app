/** The hosting project a site deploys to, for build status and logs (this device only). */
export interface DeployHostLink {
  /** A host's ID (see DeployHostOption). */
  host: string;
  accountId: string;
  accountName?: string;
  project: string;
  /** "pages" (default) or "worker" (Workers Builds). */
  /** What sort of project it is, for hosts with more than one ("pages" or "worker" on Cloudflare). */
  kind?: string;
  tag?: string;
  domain?: string;
}

/** One account a deploy token can read. */
export interface DeployHostAccount {
  id: string;
  name: string;
}
/** A saved deploy token (never the token itself): the accounts it reads. */
export interface DeployConnection {
  id: string;
  host: string;
  /** The account names, for display. */
  label: string;
  accounts: DeployHostAccount[];
  createdAt: string;
}

/** A hosting company the app can read builds from. */
export interface DeployHostOption {
  id: string;
  name: string;
  /** At least one token is saved on this device. */
  hasToken: boolean;
  /** The saved tokens; a site reads through the one that covers its account. */
  connections: DeployConnection[];
  tokenHelp?: string;
  /** What the optional account field is called; absent = the host has none. */
  accountLabel?: string;
  accountHelp?: string;
}

export interface DeployHostInfo {
  hosts: DeployHostOption[];
  link?: DeployHostLink;
}

export interface DeployHostProject {
  accountId: string;
  accountName: string;
  project: string;
  domain: string;
  /** "github", "gitlab", or "" for direct upload. */
  source: string;
  kind: string;
  tag?: string;
}

/** The tail of a deployment's build log. */
export interface DeployLog {
  lines: string[];
  total: number;
  truncated: boolean;
  url?: string;
}

/** One build or deployment on the linked hosting project. */
export interface DeployRun {
  id: string;
  state: "success" | "failure" | "pending" | "neutral";
  detail: string;
  branch?: string;
  commit?: string;
  message?: string;
  trigger?: string;
  created: string;
  url?: string;
}

export interface DeployHistory {
  linked: boolean;
  link?: DeployHostLink;
  /** "Cloudflare" */
  hostName?: string;
  /** "Cloudflare Worker" */
  label?: string;
  runs: DeployRun[];
  url?: string;
}
