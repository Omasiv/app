export interface OfflineNoteProps {
  online: boolean;
  /** What needs the connection, as the start of a sentence: "Saving settings". */
  needs: string;
}

/** Says, while offline, that something on this screen needs a connection. Nothing when online. */
export function OfflineNote({ online, needs }: OfflineNoteProps) {
  if (online) return null;
  return <p role="note" className="pr-muted">{`You're offline. ${needs} needs a connection.`}</p>;
}
