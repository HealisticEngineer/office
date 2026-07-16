package ooxml

import (
	"encoding/xml"
	"fmt"
)

const relationshipsNamespace = "http://schemas.openxmlformats.org/package/2006/relationships"

// Common relationship type URIs used across docx/pptx/xlsx packages.
const (
	RelTypeOfficeDocument     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	RelTypeCoreProperties     = "http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties"
	RelTypeExtendedProperties = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties"
	RelTypeImage              = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"
)

// Relationship is a single OPC relationship entry.
type Relationship struct {
	ID         string `xml:"Id,attr"`
	Type       string `xml:"Type,attr"`
	Target     string `xml:"Target,attr"`
	TargetMode string `xml:"TargetMode,attr,omitempty"`
}

type relsDoc struct {
	XMLName       xml.Name       `xml:"Relationships"`
	Xmlns         string         `xml:"xmlns,attr"`
	Relationships []Relationship `xml:"Relationship"`
}

// RelationshipBuilder accumulates relationships for a single part (e.g. the
// package root, or "word/document.xml") and allocates sequential rIds.
type RelationshipBuilder struct {
	rels []Relationship
	next int
}

// NewRelationshipBuilder creates an empty relationship builder. Ids are
// allocated starting at rId1.
func NewRelationshipBuilder() *RelationshipBuilder {
	return &RelationshipBuilder{next: 1}
}

// Add registers an internal relationship (target is a path inside the
// package, relative to the referencing part) and returns its allocated rId.
func (b *RelationshipBuilder) Add(relType, target string) string {
	id := fmt.Sprintf("rId%d", b.next)
	b.next++
	b.rels = append(b.rels, Relationship{ID: id, Type: relType, Target: target})
	return id
}

// AddExternal registers a relationship pointing outside the package (e.g. a
// hyperlink) and returns its allocated rId.
func (b *RelationshipBuilder) AddExternal(relType, target string) string {
	id := fmt.Sprintf("rId%d", b.next)
	b.next++
	b.rels = append(b.rels, Relationship{ID: id, Type: relType, Target: target, TargetMode: "External"})
	return id
}

// Len reports how many relationships have been added.
func (b *RelationshipBuilder) Len() int {
	return len(b.rels)
}

// XML serializes the accumulated relationships into a .rels part body.
func (b *RelationshipBuilder) XML() ([]byte, error) {
	doc := relsDoc{Xmlns: relationshipsNamespace, Relationships: b.rels}
	return Marshal(doc)
}

// RootRelationships builds the standard package-level _rels/.rels part
// linking to the main document part plus core/extended properties.
func RootRelationships(mainPartTarget string) ([]byte, error) {
	b := NewRelationshipBuilder()
	b.Add(RelTypeOfficeDocument, mainPartTarget)
	b.Add(RelTypeCoreProperties, "docProps/core.xml")
	b.Add(RelTypeExtendedProperties, "docProps/app.xml")
	return b.XML()
}
