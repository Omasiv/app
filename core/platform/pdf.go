package platform

// PDFRenderer draws the first page of a PDF, for thumbnails and previews. On Apple platforms the
// shell implements it with PDFKit. The signature uses only what gomobile can bind (ADR 0010).
type PDFRenderer interface {
	// RenderFirstPage returns a PNG of the first page of pdf.
	RenderFirstPage(pdf []byte) ([]byte, error)
}
