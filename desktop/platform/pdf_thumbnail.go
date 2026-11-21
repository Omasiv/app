package platform

import (
	"context"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// NewPDFThumbnailRenderer renders locally using Quick Look on macOS or
// Poppler when installed on Linux. At most two renderers run at a time.
func NewPDFThumbnailRenderer() func(context.Context, []byte) ([]byte, error) {
	slots := make(chan struct{}, 2)
	return func(ctx context.Context, data []byte) ([]byte, error) {
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		dir, err := os.MkdirTemp("", "pressroom-pdf-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		input := filepath.Join(dir, "preview.pdf")
		if err := os.WriteFile(input, data, 0o600); err != nil {
			return nil, err
		}
		output := input + ".png"
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.CommandContext(ctx, "/usr/bin/qlmanage", "-t", "-s", "320", "-o", dir, input)
		case "linux":
			stem := filepath.Join(dir, "page")
			output = stem + ".png"
			cmd = exec.CommandContext(
				ctx,
				"pdftoppm",
				"-f",
				"1",
				"-l",
				"1",
				"-scale-to",
				"320",
				"-singlefile",
				"-png",
				input,
				stem,
			)
		default:
			return nil, fmt.Errorf("PDF thumbnails are unavailable on this platform")
		}
		if err := cmd.Run(); err != nil {
			return nil, err
		}
		f, err := os.Open(output)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		const limit = 2 << 20
		image, err := io.ReadAll(io.LimitReader(f, limit+1))
		if err != nil {
			return nil, err
		}
		if len(image) > limit {
			return nil, fmt.Errorf("PDF thumbnail exceeds the output limit")
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		if _, err := png.DecodeConfig(f); err != nil {
			return nil, err
		}
		return image, nil
	}
}
