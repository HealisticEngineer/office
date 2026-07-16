package ooxml

import (
	"encoding/xml"
	"path"
	"sort"
	"strings"
)

const contentTypesNamespace = "http://schemas.openxmlformats.org/package/2006/content-types"

// defaultContentTypes maps a lowercase file extension (without the dot) to
// the OPC Default content type used when a part has no explicit override.
var defaultContentTypes = map[string]string{
	"rels": "application/vnd.openxmlformats-package.relationships+xml",
	"xml":  "application/xml",
	"png":  "image/png",
	"jpeg": "image/jpeg",
	"jpg":  "image/jpeg",
	"gif":  "image/gif",
	"bmp":  "image/bmp",
}

type ctTypes struct {
	XMLName   xml.Name     `xml:"Types"`
	Xmlns     string       `xml:"xmlns,attr"`
	Defaults  []ctDefault  `xml:"Default"`
	Overrides []ctOverride `xml:"Override"`
}

type ctDefault struct {
	Extension   string `xml:"Extension,attr"`
	ContentType string `xml:"ContentType,attr"`
}

type ctOverride struct {
	PartName    string `xml:"PartName,attr"`
	ContentType string `xml:"ContentType,attr"`
}

// buildContentTypes generates [Content_Types].xml for the given parts. Parts
// added with an explicit ContentType get an Override entry; parts added via
// AddDefault get a Default entry based on their file extension (looked up in
// defaultContentTypes - the extension must be a known one).
func buildContentTypes(parts []Part) []byte {
	extSet := map[string]bool{"rels": true, "xml": true}
	var overrides []ctOverride

	for _, part := range parts {
		if part.ContentType != "" {
			overrides = append(overrides, ctOverride{
				PartName:    "/" + part.Name,
				ContentType: part.ContentType,
			})
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(path.Ext(part.Name), "."))
		if ext != "" {
			extSet[ext] = true
		}
	}

	exts := make([]string, 0, len(extSet))
	for ext := range extSet {
		exts = append(exts, ext)
	}
	sort.Strings(exts)

	defaults := make([]ctDefault, 0, len(exts))
	for _, ext := range exts {
		ct, ok := defaultContentTypes[ext]
		if !ok {
			// Unknown extension with no explicit content type: fall back to
			// generic octet-stream rather than failing the whole package.
			ct = "application/octet-stream"
		}
		defaults = append(defaults, ctDefault{Extension: ext, ContentType: ct})
	}

	doc := ctTypes{Xmlns: contentTypesNamespace, Defaults: defaults, Overrides: overrides}
	out, err := Marshal(doc)
	if err != nil {
		// Marshaling a struct of plain strings cannot fail; guard for
		// completeness without adding an error return to buildContentTypes.
		panic(err)
	}
	return out
}
