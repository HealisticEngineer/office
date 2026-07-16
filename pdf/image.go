package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
)

// pdfImageData holds an image already encoded in a form directly embeddable
// as a PDF Image XObject stream.
type pdfImageData struct {
	width, height    int
	bitsPerComponent int
	colorSpace       string // "DeviceRGB" or "DeviceGray"
	filter           string // "DCTDecode" (JPEG passthrough) or "FlateDecode" (decoded PNG)
	data             []byte
}

// decodePDFImage inspects data (PNG or JPEG) and returns a form ready to
// embed as a PDF Image XObject: JPEGs are passed through unmodified using
// the DCTDecode filter; PNGs are fully decoded to raw RGB samples and
// re-compressed with FlateDecode (alpha transparency is dropped - SMask
// support is a known limitation, deferred to a future enhancement).
func decodePDFImage(data []byte) (*pdfImageData, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("pdf: unsupported image data: %w", err)
	}

	switch format {
	case "jpeg":
		colorSpace := "DeviceRGB"
		if cfg.ColorModel == color.GrayModel {
			colorSpace = "DeviceGray"
		}
		return &pdfImageData{
			width: cfg.Width, height: cfg.Height,
			bitsPerComponent: 8, colorSpace: colorSpace, filter: "DCTDecode",
			data: data,
		}, nil

	case "png":
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("pdf: decoding png: %w", err)
		}
		bounds := img.Bounds()
		w, h := bounds.Dx(), bounds.Dy()
		raw := make([]byte, 0, w*h*3)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				raw = append(raw, byte(r>>8), byte(g>>8), byte(b>>8))
			}
		}
		var compressed bytes.Buffer
		zw := zlib.NewWriter(&compressed)
		if _, err := zw.Write(raw); err != nil {
			return nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, err
		}
		return &pdfImageData{
			width: w, height: h,
			bitsPerComponent: 8, colorSpace: "DeviceRGB", filter: "FlateDecode",
			data: compressed.Bytes(),
		}, nil

	default:
		return nil, fmt.Errorf("pdf: unsupported image format %q (only png and jpeg are supported)", format)
	}
}
