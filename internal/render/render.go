package render

import (
	"fmt"
	"strings"
	"golang.org/x/net/html"
)

func RenderTerminal(src string) string {
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return src
	}
	var b strings.Builder
	renderNode(doc, &b, false, nil)
	return strings.TrimSpace(b.String())
}

func RenderPlain(src string) string {
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return stripTagsSimple(src)
	}
	var b strings.Builder
	renderNode(doc, &b, true, nil)
	return strings.TrimSpace(b.String())
}

type styleState struct {
	bold      bool
	underline bool
	color     string
}

func renderNode(n *html.Node, w *strings.Builder, plain bool, s *styleState) {
	if s == nil {
		s = &styleState{}
	}
	switch n.Type {
	case html.TextNode:
		text := n.Data
		if plain {
			w.WriteString(text)
		} else {
			writeStyled(w, text, s)
		}
	case html.DocumentNode:
		renderChildren(n, w, plain, s)
	case html.ElementNode:
		prev := *s
		switch n.Data {
		case "b", "strong":
			s.bold = true
		case "i", "em", "u":
			s.underline = true
		case "font":
			for _, a := range n.Attr {
				if a.Key == "color" {
					s.color = a.Val
				}
			}
		case "span":
			skipSpan := false
			for _, a := range n.Attr {
				if a.Key == "class" {
					for _, cls := range strings.Fields(a.Val) {
						if cls == "DC" || cls == "dic" {
							skipSpan = true
						}
						if cls == "dic" {
						}
					}
				}
				if a.Key == "style" {
					if c := extractColor(a.Val); c != "" {
						s.color = c
					}
				}
			}
			if skipSpan {
				*s = prev
				return
			}
		case "br":
			w.WriteByte('\n')
			*s = prev
			return
		case "p", "div", "table", "tr":
			w.WriteByte('\n')
		case "td":
			renderChildren(n, w, plain, s)
			w.WriteString("  ")
			*s = prev
			return
		case "ol":
			idx := 0
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && c.Data == "li" {
					idx++
					fmt.Fprintf(w, "\n  %d. ", idx)
					renderChildren(c, w, plain, s)
				}
			}
			*s = prev
			return
		case "ul":
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && c.Data == "li" {
					w.WriteString("\n  - ")
					renderChildren(c, w, plain, s)
				}
			}
			*s = prev
			return
		case "li":
			*s = prev
			return
		case "a":
			href := ""
			for _, a := range n.Attr {
				if a.Key == "href" {
					href = a.Val
				}
			}
			renderChildren(n, w, plain, s)
			if href != "" {
				fmt.Fprintf(w, " (%s)", href)
			}
			*s = prev
			return
		case "pre":
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.TextNode {
					w.WriteString(c.Data)
				}
			}
			*s = prev
			return
		}
		renderChildren(n, w, plain, s)
		*s = prev
	}
}

func renderChildren(n *html.Node, w *strings.Builder, plain bool, s *styleState) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		renderNode(c, w, plain, s)
	}
}

func writeStyled(w *strings.Builder, text string, s *styleState) {
	codes := []string{}
	if s.bold {
		codes = append(codes, "1")
	}
	if s.underline {
		codes = append(codes, "4")
	}
	if col, ok := ansiColor(s.color); ok {
		codes = append(codes, col)
	}
	if len(codes) > 0 {
		fmt.Fprintf(w, "\033[%sm%s\033[0m", strings.Join(codes, ";"), text)
	} else {
		w.WriteString(text)
	}
}

func ansiColor(name string) (string, bool) {
	m := map[string]string{
		"red": "31", "green": "32", "yellow": "33", "blue": "34",
		"magenta": "35", "cyan": "36", "white": "37", "black": "30",
		"darkred": "31", "darkgreen": "32", "darkblue": "34",
		"orange": "33", "gray": "90", "grey": "90",
		"lightgray": "37", "lightgrey": "37", "darkgray": "90", "darkgrey": "90",
	}
	if c, ok := m[strings.ToLower(name)]; ok {
		return c, true
	}
	return "", false
}

func extractColor(style string) string {
	style = strings.ToLower(style)
	if idx := strings.Index(style, "color:"); idx >= 0 {
		rest := strings.TrimSpace(style[idx+6:])
		if end := strings.IndexAny(rest, "; "); end >= 0 {
			return rest[:end]
		}
		return strings.TrimRight(rest, ";")
	}
	return ""
}

func stripTagsSimple(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
		} else if r == '>' {
			inTag = false
		} else if !inTag {
			b.WriteRune(r)
		}
	}
	return b.String()
}
