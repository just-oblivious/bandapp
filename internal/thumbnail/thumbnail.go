// Package thumbnail makes small copies of raster logos for list views, which
// show logos in small tiles; detail views keep the full logo.
package thumbnail

import (
	"bytes"
	"image"
	_ "image/gif"  // register the GIF decoder
	_ "image/jpeg" // register the JPEG decoder
	"image/png"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register the WebP decoder
)

const (
	// Size is the largest width or height of a thumbnail. List tiles are 52 CSS
	// pixels, so this stays sharp on 3x screens.
	Size = 160

	// maxPixels limits the images decoded, so a small file that expands into a
	// huge image can't use up the server's memory.
	maxPixels = 50_000_000
)

// Make returns a PNG thumbnail of a raster image that fits in Size x Size. It
// returns nil when there is no point in one, so the full image should be used:
// for vector (SVG) and undecodable images, images that already fit, and when
// the thumbnail would not be smaller.
func Make(data []byte) []byte {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil
	}
	if cfg.Width <= Size && cfg.Height <= Size {
		return nil
	}
	if cfg.Width*cfg.Height > maxPixels {
		return nil
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}

	b := src.Bounds()
	w, h := Size, Size
	if b.Dx() >= b.Dy() {
		h = max(1, b.Dy()*Size/b.Dx())
	} else {
		w = max(1, b.Dx()*Size/b.Dy())
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)

	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, dst); err != nil || buf.Len() >= len(data) {
		return nil
	}
	return buf.Bytes()
}
