package nova

import (
	"fmt"
	"html"
	"strings"
)

type Meta struct {
	Title       string
	Description string
	Keywords    []string
	Canonical   string
	Robots      string
	OGTitle     string
	OGDesc      string
	OGImage     string
	OGType      string
	TwitterCard string 
	JSONLD      string 
}

type MetaFunc func(c *Context) Meta

func (m Meta) renderHTML() string {
	var b strings.Builder

	title := m.Title
	if title == "" {
		title = "Nova App"
	}
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(title))

	if m.Description != "" {
		fmt.Fprintf(&b, "  <meta name=\"description\" content=\"%s\" />\n", html.EscapeString(m.Description))
	}
	if len(m.Keywords) > 0 {
		fmt.Fprintf(&b, "  <meta name=\"keywords\" content=\"%s\" />\n", html.EscapeString(strings.Join(m.Keywords, ", ")))
	}
	if m.Robots != "" {
		fmt.Fprintf(&b, "  <meta name=\"robots\" content=\"%s\" />\n", html.EscapeString(m.Robots))
	}
	if m.Canonical != "" {
		fmt.Fprintf(&b, "  <link rel=\"canonical\" href=\"%s\" />\n", html.EscapeString(m.Canonical))
	}

	ogTitle := m.OGTitle
	if ogTitle == "" {
		ogTitle = title
	}
	fmt.Fprintf(&b, "  <meta property=\"og:title\" content=\"%s\" />\n", html.EscapeString(ogTitle))

	ogDesc := m.OGDesc
	if ogDesc == "" {
		ogDesc = m.Description
	}
	if ogDesc != "" {
		fmt.Fprintf(&b, "  <meta property=\"og:description\" content=\"%s\" />\n", html.EscapeString(ogDesc))
	}

	ogType := m.OGType
	if ogType == "" {
		ogType = "website"
	}
	fmt.Fprintf(&b, "  <meta property=\"og:type\" content=\"%s\" />\n", html.EscapeString(ogType))

	if m.OGImage != "" {
		fmt.Fprintf(&b, "  <meta property=\"og:image\" content=\"%s\" />\n", html.EscapeString(m.OGImage))
	}

	twCard := m.TwitterCard
	if twCard == "" && m.OGImage != "" {
		twCard = "summary_large_image"
	}
	if twCard != "" {
		fmt.Fprintf(&b, "  <meta name=\"twitter:card\" content=\"%s\" />\n", html.EscapeString(twCard))
	}

	if m.JSONLD != "" {
		fmt.Fprintf(&b, "  <script type=\"application/ld+json\">%s</script>\n", m.JSONLD)
	}

	return strings.TrimRight(b.String(), "\n")
}