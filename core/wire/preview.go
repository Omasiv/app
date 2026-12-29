package wire

// Live preview (ADR 0267).

// PreviewPlan is Value for PreviewPrepare: how the shell serves the site from the preview's folder.
type PreviewPlan struct {
	Generator string `json:"generator"` // "" when the site's generator is not known
	Supported bool   `json:"supported"`
	// Argv is run in the folder, with "{port}" replaced by a free port. It is empty while a step is missing.
	Argv   []string       `json:"argv"`
	Needs  []PreviewNeed  `json:"needs"`
	Limits []PreviewLimit `json:"limits"`
	Page   string         `json:"page"` // the open post's address on the site, "" when it has none that is known
}

// PreviewNeed is something the generator needs, with the command that gets it, to copy. With a Program, the shell looks
// for that program. With none, it is a step that is known to be missing.
type PreviewNeed struct {
	Name    string `json:"name"`
	Program string `json:"program"`
	Command string `json:"command"`
	URL     string `json:"url"`
}

// PreviewLimit is something the preview lacks. Kind is "submodule" or "link", with the paths that are not in the folder,
// or "network": other devices on the network can open the preview.
type PreviewLimit struct {
	Kind  string   `json:"kind"`
	Paths []string `json:"paths"`
}
