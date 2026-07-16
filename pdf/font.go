package pdf

import "strings"

// Font identifies one of the 14 standard PDF base fonts. These are always
// available in PDF viewers and require no embedding.
type Font string

// The 14 standard PDF base fonts.
const (
	Helvetica            Font = "Helvetica"
	HelveticaBold        Font = "Helvetica-Bold"
	HelveticaOblique     Font = "Helvetica-Oblique"
	HelveticaBoldOblique Font = "Helvetica-BoldOblique"
	TimesRoman           Font = "Times-Roman"
	TimesBold            Font = "Times-Bold"
	TimesItalic          Font = "Times-Italic"
	TimesBoldItalic      Font = "Times-BoldItalic"
	Courier              Font = "Courier"
	CourierBold          Font = "Courier-Bold"
	CourierOblique       Font = "Courier-Oblique"
	CourierBoldOblique   Font = "Courier-BoldOblique"
	Symbol               Font = "Symbol"
	ZapfDingbats         Font = "ZapfDingbats"
)

// avgWidthFactor returns an approximate average glyph width, as a fraction
// of the font size, used for word-wrap layout. Courier is exact (it is
// truly monospaced at 0.6em); Helvetica/Times use a conservative average
// rather than full per-glyph AFM metrics, which is a known simplification -
// text may wrap slightly earlier than a full metrics table would allow.
func avgWidthFactor(font Font) float64 {
	switch {
	case strings.HasPrefix(string(font), "Courier"):
		return 0.6
	case strings.HasPrefix(string(font), "Times"):
		return 0.5
	default: // Helvetica family and fallback
		return 0.556
	}
}

// TextWidth estimates the rendered width (in points) of text set in font at
// sizePt, using an average-glyph-width approximation (see avgWidthFactor).
func TextWidth(text string, font Font, sizePt float64) float64 {
	return float64(len([]rune(text))) * avgWidthFactor(font) * sizePt
}
