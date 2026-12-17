package platform

import "context"

// PDFRenderer draws the first page of a PDF, for thumbnails and previews. On Apple platforms the
// shell implements it with PDFKit.
type PDFRenderer interface {
	// RenderFirstPage returns a PNG of the first page of pdf.
	RenderFirstPage(ctx context.Context, pdf []byte) (png []byte, err error)
}
