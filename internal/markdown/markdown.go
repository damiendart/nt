// Copyright (C) Damien Dart, <damiendart@pobox.com>.
// This file is distributed under the MIT licence. For more information,
// please refer to the accompanying "LICENCE" file.

package markdown

import (
	"bytes"
	"io"
	"strings"

	meta "github.com/yuin/goldmark-meta/v2"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	goldmarkhtml "github.com/yuin/goldmark/v2/renderer/html"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Service provides functionality for rendering Markdown documents.
type Service struct {
	parser   parser.Parser
	renderer renderer.Renderer[io.Writer]
}

// NewService returns a new instance of Service.
func NewService() Service {
	return Service{
		parser: parser.New(
			parser.WithExtensions(
				extension.NewGFMParser(),
				extension.NewFootnoteParser(),
				extension.NewTypographerParser(),
				meta.Parser,
			),
		),
		renderer: goldmarkhtml.New(
			goldmarkhtml.WithExtensions(
				extension.NewGFMHTMLRenderer(),
				extension.NewFootnoteHTMLRenderer(),
			),
		),
	}
}

// Render returns the HTML version of Markdown provided in src.
func (s Service) Render(buf *bytes.Buffer, src []byte) error {
	var b bytes.Buffer

	if err := s.renderer.Render(&b, src, s.parser.Parse(src)); err != nil {
		return err
	}

	fragment, err := html.ParseFragment(
		&b,
		&html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div},
	)
	if err != nil {
		return err
	}

	for _, n := range fragment {
		parseWikilinks(n)
		if err := html.Render(buf, n); err != nil {
			return err
		}
	}

	return nil
}

func parseWikilinks(node *html.Node) {
	if node.Type == html.ElementNode {
		for child := node.FirstChild; child != nil; {
			next := child.NextSibling

			if child.Type == html.TextNode {
				before, after, f := strings.Cut(child.Data, "[[")
				if f && strings.Contains(after, "]]") {
					link, rest, _ := strings.Cut(after, "]]")
					linkText := link

					if strings.Contains(link, "|") {
						link, linkText, _ = strings.Cut(link, "|")
					}

					if link[0] != '.' {
						link = "/" + link
					}

					node.InsertBefore(&html.Node{Type: html.TextNode, Data: before}, child)

					linkNode := html.Node{
						Type: html.ElementNode,
						Data: "a",
						Attr: []html.Attribute{
							{Key: "class", Val: "wikilink"},
							{Key: "href", Val: link},
						},
					}
					linkNode.AppendChild(&html.Node{Type: html.TextNode, Data: linkText})
					node.InsertBefore(&linkNode, child)

					afterNode := html.Node{Type: html.TextNode, Data: rest}
					node.InsertBefore(&afterNode, child)

					node.RemoveChild(child)

					next = &afterNode
				}
			}

			child = next
		}
	}

	for c := node.FirstChild; c != nil; c = c.NextSibling {
		parseWikilinks(c)
	}
}
