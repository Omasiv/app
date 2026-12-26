package wire

// MediaDraftState is a draft that touches an asset: Deleted when the draft removes it.
type MediaDraftState struct {
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
}

// MediaUsage is an entry that refers to an asset. Draft names the draft that holds the entry's shown version; "" is
// the publish branch.
type MediaUsage struct {
	Collection string `json:"collection"`
	Path       string `json:"path"`
	Draft      string `json:"draft"`
}

// MediaAsset is one image or file in a site's library. Size is valid only when SizeKnown: a file whose contents
// are not local on a blob-free clone has no size yet.
type MediaAsset struct {
	ID        string            `json:"id"`
	Source    string            `json:"source"` // "repo" or "s3"
	Target    string            `json:"target"`
	Path      string            `json:"path"`
	Key       string            `json:"key"`
	URL       string            `json:"url"`
	Kind      string            `json:"kind"` // image, pdf or file
	Size      int64             `json:"size"`
	SizeKnown bool              `json:"sizeKnown"`
	OnBranch  bool              `json:"onBranch"`
	Drafts    []MediaDraftState `json:"drafts"`
	Usage     []MediaUsage      `json:"usage"`
	// The asset's metadata, and the base its next edit must name. MetaOwner is the draft that holds it, "" for the publish branch.
	AltSet    bool    `json:"altSet"`
	Alt       string  `json:"alt"`
	FocalSet  bool    `json:"focalSet"`
	FocalX    float64 `json:"focalX"`
	FocalY    float64 `json:"focalY"`
	MetaBase  string  `json:"metaBase"`
	MetaOwner string  `json:"metaOwner"`
}

// MediaTargetStatus says whether a target's objects were all listed; Reason says why not.
type MediaTargetStatus struct {
	Target   string `json:"target"`
	Complete bool   `json:"complete"`
	Reason   string `json:"reason"`
}

// MediaLibraryPage is one page of the library. Incomplete: an entry could not be read or the entries were truncated,
// so usage may be short. NextCursor is the last ID of the page, when there is a next page.
type MediaLibraryPage struct {
	Assets     []MediaAsset        `json:"assets"`
	Statuses   []MediaTargetStatus `json:"statuses"`
	Incomplete bool                `json:"incomplete"`
	NextCursor string              `json:"nextCursor"`
}

// MediaS3Identity is the device's end of one S3 target: its endpoint, region and keys (ADR 0015). The shell keeps the
// keys in its secrets store and passes them on each call; the core keeps none.
type MediaS3Identity struct {
	Target    string `json:"target"`
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	AccessKey string `json:"accessKey"`
	Secret    string `json:"secret"`
}

// Codes for the media refusals that are not the caller's input (ADR 0055). The others are invalid.
const (
	CodeLFSRefused = "lfsRefused" // the folder is tracked by Git LFS, which the app cannot write
	CodeNoStorage  = "noStorage"  // the target is in object storage and this device has no storage for it
)

// MediaRef is a file that was stored: the address a page uses, its repository path or object key, and its size.
type MediaRef struct {
	URL      string   `json:"url"`
	Path     string   `json:"path"`
	Key      string   `json:"key"`
	Width    int      `json:"width"`
	Height   int      `json:"height"`
	Warnings []string `json:"warnings"`
}

// MediaAdded is a file added to an entry (ADR 0189): where it is, and the draft that holds it, whose revision is the
// entry's new base. Draft and Rev are empty for an object in storage.
type MediaAdded struct {
	Ref   MediaRef `json:"ref"`
	Draft string   `json:"draft"`
	Rev   string   `json:"rev"`
}

// MediaConvertResult is a conversion: the copy that was made, the entries whose drafts now point at it, and the entries
// that keep the original because they already had a draft.
type MediaConvertResult struct {
	Ref     MediaRef     `json:"ref"`
	Entries []MediaUsage `json:"entries"`
	Skipped []MediaUsage `json:"skipped"`
}
