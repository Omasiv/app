package wire

// SyncConflict is a file changed on this device and on the remote since the last sync (a repository of files, ADR 0075), with both whole-file versions. A
// side that deleted the file has its Deleted flag set and no text (ADR 0075).
type SyncConflict struct {
	Path          string `json:"path"`
	Local         string `json:"local"`
	Remote        string `json:"remote"`
	LocalDeleted  bool   `json:"localDeleted"`
	RemoteDeleted bool   `json:"remoteDeleted"`
}

// SyncState is a repository after a sync attempt (the library or the Reader, ADR 0078). Synced is true when this device's branch matches the remote's;
// otherwise Conflicts say which files to choose between, at Revision, and nothing was pushed. Pending counts the files
// changed here since the last sync. A status read does not contact the remote, so Synced is false and Revision is "".
type SyncState struct {
	Synced    bool           `json:"synced"`
	Pending   int            `json:"pending"`
	Revision  string         `json:"revision"`
	Conflicts []SyncConflict `json:"conflicts"`
}

// SyncIncoming says whether another device has sent changes since this one last synced (ADR 0169). Checking asks the
// remote for the branch's tip and fetches nothing.
type SyncIncoming struct {
	Incoming bool `json:"incoming"`
}
