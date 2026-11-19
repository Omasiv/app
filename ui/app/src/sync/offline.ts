import { errorText, isOffline } from "@pressroom/bridge";

/** What to tell the user when something that needs the host's connection failed: that they are offline, or the error as it is. */
export function explain(err: unknown, needsConnection: string): string {
  return isOffline(err) ? `You're offline. ${needsConnection} needs a connection.` : errorText(err);
}
