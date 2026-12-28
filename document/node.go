// Package document contains semantic document elements, not layout boxes.
package document

import "github.com/23jdd/Hanmo/style"

type Kind string

const (
	KindDocument   Kind = "Document"
	KindBlock      Kind = "Block"
	KindParagraph  Kind = "Paragraph"
	KindText       Kind = "Text"
	KindSpan       Kind = "Span"
	KindLink       Kind = "Link"
	KindImage      Kind = "Image"
	KindHeading    Kind = "Heading"
	KindLineBreak  Kind = "LineBreak"
	KindPageNumber Kind = "PageNumber"
	KindPageCount  Kind = "PageCount"
	KindIns        Kind = "Ins"
	KindDel        Kind = "Del"
	KindEm         Kind = "Em"
	KindStrong     Kind = "Strong"
	KindMark       Kind = "Mark"
	KindSub        Kind = "Sub"
	KindSup        Kind = "Sup"
	KindCode       Kind = "Code"
)

type Node interface {
	Kind() Kind
	Style() style.Style
	Children() []Node
}

// Base stores the style shared by all document elements. Leaf elements
// inherit its empty Children implementation.
type Base struct {
	Properties style.Style
}

func (b Base) Style() style.Style { return b.Properties }
func (b Base) Children() []Node   { return nil }

type Document struct {
	Base
	Page     PageConfig
	Metadata Metadata
	Content  []Node
}

// Metadata contains PDF document information and the document language.
type Metadata struct {
	Title, Author, Subject, Keywords, Creator, Language string
}

func (*Document) Kind() Kind         { return KindDocument }
func (d *Document) Children() []Node { return d.Content }

func New(content ...Node) *Document {
	return &Document{Page: A4(), Content: content}
}

// Block is a vertical, block-level container.
type Block struct {
	Base
	Content []Node
}

func (*Block) Kind() Kind         { return KindBlock }
func (b *Block) Children() []Node { return b.Content }

type Paragraph struct {
	Base
	Content []Node
}

func (*Paragraph) Kind() Kind         { return KindParagraph }
func (p *Paragraph) Children() []Node { return p.Content }

type Text struct {
	Base
	Value string
}

func (*Text) Kind() Kind { return KindText }

type Span struct {
	Base
	Content []Node
}

func (*Span) Kind() Kind         { return KindSpan }
func (s *Span) Children() []Node { return s.Content }

// SemanticInline uses the same inline layout behavior as Span with a
// semantic kind and default typography determined by the style resolver.
type SemanticInline struct {
	Base
	Type    Kind
	Content []Node
}

func (s *SemanticInline) Kind() Kind       { return s.Type }
func (s *SemanticInline) Children() []Node { return s.Content }
func IsSemanticInline(k Kind) bool {
	switch k {
	case KindIns, KindDel, KindEm, KindStrong, KindMark, KindSub, KindSup, KindCode:
		return true
	}
	return false
}

type Link struct {
	Base
	Href    string
	Content []Node
}

func (*Link) Kind() Kind         { return KindLink }
func (l *Link) Children() []Node { return l.Content }

// ImageCrop identifies a rectangle in source pixels, before object fitting.
type ImageCrop struct{ X, Y, Width, Height float64 }

// Image may participate in either block or inline layout.
// Source identifies the resource; no I/O happens while constructing a node.
type Image struct {
	Base
	Source string
	Alt    string
	Crop   *ImageCrop
}

func (*Image) Kind() Kind { return KindImage }

type Heading struct {
	Base
	Level         int
	BookmarkTitle string
	NoBookmark    bool
	Content       []Node
}

func (*Heading) Kind() Kind         { return KindHeading }
func (h *Heading) Children() []Node { return h.Content }

type LineBreak struct{ Base }

func (*LineBreak) Kind() Kind { return KindLineBreak }
