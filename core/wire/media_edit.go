package wire

// MediaRect is a crop box in pixels of the image after rotating and flipping.
type MediaRect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// MediaStop is one colour stop of a gradient: a #rrggbb colour at a position (0 to 100).
type MediaStop struct {
	Color string `json:"color"`
	Pos   int    `json:"pos"`
}

// MediaGradient is a background that is not one flat colour: linear, radial, or a four-corner mesh.
type MediaGradient struct {
	Kind   string      `json:"kind"`
	Angle  int         `json:"angle"`
	Stops  []MediaStop `json:"stops"`
	Center string      `json:"center"`
	Colors []string    `json:"colors"`
}

// MediaEdit is a change to an image. Steps run in order: rotate, flip, crop, resize, canvas, background, then encode.
// CropSet and GradientSet say whether Crop and Gradient apply. Format is "jpeg", "png", "webp" or "avif".
type MediaEdit struct {
	Rotate      int           `json:"rotate"`
	FlipH       bool          `json:"flipH"`
	FlipV       bool          `json:"flipV"`
	CropSet     bool          `json:"cropSet"`
	Crop        MediaRect     `json:"crop"`
	Width       int           `json:"width"`
	Height      int           `json:"height"`
	CanvasW     int           `json:"canvasW"`
	CanvasH     int           `json:"canvasH"`
	Inset       int           `json:"inset"`
	OuterRadius int           `json:"outerRadius"`
	InnerRadius int           `json:"innerRadius"`
	Background  string        `json:"background"`
	GradientSet bool          `json:"gradientSet"`
	Gradient    MediaGradient `json:"gradient"`
	Format      string        `json:"format"`
	Quality     int           `json:"quality"`
	Lossless    bool          `json:"lossless"`
}

// MediaPreview is an edit's result, not saved. Data is the image's bytes, base64.
type MediaPreview struct {
	MIME       string `json:"mime"`
	Ext        string `json:"ext"`
	DataBase64 string `json:"dataBase64"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Size       int    `json:"size"`
}

// MediaMetadata is an asset's alt text and focal point. AltSet and FocalSet say whether they are set; an unset alt or
// focal point is not an empty one.
type MediaMetadata struct {
	AltSet   bool    `json:"altSet"`
	Alt      string  `json:"alt"`
	FocalSet bool    `json:"focalSet"`
	FocalX   float64 `json:"focalX"`
	FocalY   float64 `json:"focalY"`
}

// MediaMetadataSaved is a metadata save: the draft it went to, and whether anything changed.
type MediaMetadataSaved struct {
	Draft   string `json:"draft"`
	Changed bool   `json:"changed"`
}

// CodeInUse is a delete refused because entries still use a file. Reply.DetailJSON is a MediaInUseDetail.
const CodeInUse = "inUse"

// CodeUsageUnknown is a delete refused because an entry could not be read, so its uses are not known; a forced delete goes ahead.
const CodeUsageUnknown = "usageUnknown"

// MediaExport is a library file's whole bytes, base64, with the name and type it has in the library.
type MediaExport struct {
	Name       string `json:"name"`
	MIME       string `json:"mime"`
	DataBase64 string `json:"dataBase64"`
}

// MediaInUseFile is one file a delete would leave dangling, with the entries that use it.
type MediaInUseFile struct {
	Path string       `json:"path"`
	Uses []MediaUsage `json:"uses"`
}

// MediaInUseDetail is Reply.DetailJSON for "inUse": each file in use, and what uses it.
type MediaInUseDetail struct {
	Files []MediaInUseFile `json:"files"`
}
