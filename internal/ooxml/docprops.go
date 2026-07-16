package ooxml

import (
	"encoding/xml"
	"time"
)

// coreProperties models docProps/core.xml. Element names include their
// namespace prefixes directly (e.g. "dc:title") since encoding/xml writes
// struct tag names verbatim - this is the standard workaround for emitting
// prefixed XML without a full namespace-aware marshaler.
type coreProperties struct {
	XMLName        xml.Name `xml:"cp:coreProperties"`
	XmlnsCP        string   `xml:"xmlns:cp,attr"`
	XmlnsDC        string   `xml:"xmlns:dc,attr"`
	XmlnsDCTerms   string   `xml:"xmlns:dcterms,attr"`
	XmlnsDCMIType  string   `xml:"xmlns:dcmitype,attr"`
	XmlnsXSI       string   `xml:"xmlns:xsi,attr"`
	Title          string   `xml:"dc:title,omitempty"`
	Creator        string   `xml:"dc:creator,omitempty"`
	LastModifiedBy string   `xml:"cp:lastModifiedBy,omitempty"`
	Created        *w3cdtf  `xml:"dcterms:created,omitempty"`
	Modified       *w3cdtf  `xml:"dcterms:modified,omitempty"`
}

type w3cdtf struct {
	Type  string `xml:"xsi:type,attr"`
	Value string `xml:",chardata"`
}

// CorePropertiesOptions configures docProps/core.xml generation.
type CorePropertiesOptions struct {
	Title          string
	Creator        string
	LastModifiedBy string
	Created        time.Time // zero value means "now"
}

// CoreProperties builds the docProps/core.xml part.
func CoreProperties(opts CorePropertiesOptions) ([]byte, error) {
	created := opts.Created
	if created.IsZero() {
		created = time.Now().UTC()
	}
	stamp := created.UTC().Format("2006-01-02T15:04:05Z")

	doc := coreProperties{
		XmlnsCP:        "http://schemas.openxmlformats.org/package/2006/metadata/core-properties",
		XmlnsDC:        "http://purl.org/dc/elements/1.1/",
		XmlnsDCTerms:   "http://purl.org/dc/terms/",
		XmlnsDCMIType:  "http://purl.org/dc/dcmitype/",
		XmlnsXSI:       "http://www.w3.org/2001/XMLSchema-instance",
		Title:          opts.Title,
		Creator:        opts.Creator,
		LastModifiedBy: opts.LastModifiedBy,
		Created:        &w3cdtf{Type: "dcterms:W3CDTF", Value: stamp},
		Modified:       &w3cdtf{Type: "dcterms:W3CDTF", Value: stamp},
	}
	return Marshal(doc)
}

// appProperties models docProps/app.xml.
type appProperties struct {
	XMLName           xml.Name `xml:"Properties"`
	Xmlns             string   `xml:"xmlns,attr"`
	XmlnsVT           string   `xml:"xmlns:vt,attr"`
	Application       string   `xml:"Application"`
	DocSecurity       int      `xml:"DocSecurity"`
	ScaleCrop         bool     `xml:"ScaleCrop"`
	LinksUpToDate     bool     `xml:"LinksUpToDate"`
	SharedDoc         bool     `xml:"SharedDoc"`
	HyperlinksChanged bool     `xml:"HyperlinksChanged"`
	AppVersion        string   `xml:"AppVersion"`
}

// AppProperties builds the docProps/app.xml part. application identifies the
// generating application (e.g. "github.com/HealisticEngineer/office").
func AppProperties(application string) ([]byte, error) {
	doc := appProperties{
		Xmlns:             "http://schemas.openxmlformats.org/officeDocument/2006/extended-properties",
		XmlnsVT:           "http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes",
		Application:       application,
		DocSecurity:       0,
		ScaleCrop:         false,
		LinksUpToDate:     false,
		SharedDoc:         false,
		HyperlinksChanged: false,
		AppVersion:        "1.0000",
	}
	return Marshal(doc)
}
