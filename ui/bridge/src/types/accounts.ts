/** An S3-compatible provider account on this device. Its keys stay in the keychain. */
export interface StorageIdentity {
  id: string;
  label: string;
  kind: "s3";
  endpoint: string;
  region?: string;
  /** The access key's last 4 characters. */
  accessKeyHint: string;
  createdAt: string;
}
export interface AddStorageRequest {
  label: string;
  endpoint: string;
  region?: string;
  accessKey: string;
  secret: string;
}
/** Fields left out stay; keys change only together. */
export interface StorageUpdate {
  label?: string;
  endpoint?: string;
  region?: string;
  accessKey?: string;
  secret?: string;
}
export interface StartSignInRequest {
  /** Only "github.com" for now. */
  host: string;
  /** Sign in again for this account instead of adding one. */
  accountId?: string;
}

/** What the user needs to finish a sign-in in the browser. */
export interface SignIn {
  id: string;
  /** The code the user types at verificationUri. */
  userCode: string;
  verificationUri: string;
  /** ISO 8601 time after which the code no longer works. */
  expiresAt: string;
}

export type AuthKind = "token" | "github-app" | "gitlab-oauth";
export type HostKind = "github" | "gitlab" | "bitbucket" | "gitea" | "generic";

/** A saved sign-in for one git host. Its token stays in the OS keychain. */
export interface Account {
  id: string;
  /** Host name of the git server, with the port if it is not the default. */
  host: string;
  kind: HostKind;
  /** Sent with the token; left out when the host kind's convention is used. */
  username?: string;
  label: string;
  /** ISO 8601 time the account was added. */
  createdAt: string;
  /** How the account signs in: a token entered by hand, or a GitHub App sign-in the app keeps fresh. */
  auth: AuthKind;
  /** The host's own ID for the user, when known. */
  remoteId?: string;
  /** The host's picture of the user (GitHub sign-ins). */
  avatarUrl?: string;
  /** Commit author overrides; absent = the host's default. */
  authorName?: string;
  authorEmail?: string;
}

/** Changes to a git identity: a field left out stays; "" clears an author field. */
export interface AccountUpdate {
  label?: string;
  authorName?: string;
  authorEmail?: string;
}

export interface AddAccountRequest {
  /** Host name, or any URL on the host. */
  host: string;
  /** Leave out to detect from the host. */
  kind?: HostKind;
  username?: string;
  label?: string;
  /** Kept in the OS keychain; never returned by any call. */
  token: string;
}
