package wire

// LibraryConflict is a file changed on this device and on the remote since the last sync, with both whole-file versions. A
// side that deleted the file has its Deleted flag set and no text (ADR 0075).
type LibraryConflict struct {
	Path          string `json:"path"`
	Local         string `json:"local"`
	Remote        string `json:"remote"`
	LocalDeleted  bool   `json:"localDeleted"`
	RemoteDeleted bool   `json:"remoteDeleted"`
}

// LibrarySyncState is the library after a sync attempt. Synced is true when this device's branch matches the remote's;
// otherwise Conflicts say which files to choose between, at Revision, and nothing was pushed. Pending counts the files
// changed here since the last sync. A status read does not contact the remote, so Synced is false and Revision is "".
type LibrarySyncState struct {
	Synced    bool              `json:"synced"`
	Pending   int               `json:"pending"`
	Revision  string            `json:"revision"`
	Conflicts []LibraryConflict `json:"conflicts"`
}
