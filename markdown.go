// Package markdown renders GitHub-flavoured Markdown for Laravel for Go (goldmark): raw HTML
// escaped, stripped or allowed, unsafe link schemes blanked, optional heading permalinks, and
// language-* classes on fenced code for client-side highlighting.
package markdown

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"strings"
	"sync"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	laravel "go.laravel.com"
)

// HTML input modes.
const (
	Escape = "escape" // show raw HTML as text (default)
	Strip  = "strip"  // drop it
	Allow  = "allow"  // pass it through (trusted input only)
)

// Permalink is the heading anchor markup:
// <a id=".." href="#.." class=".." aria-hidden="true" title="Permalink">#</a>.
type Permalink struct {
	Symbol    string // default "#"
	HTMLClass string // default "md-anchor"
	IDPrefix  string // prepended as prefix-slug when not empty
}

// Config holds the renderer settings.
type Config struct {
	HTMLInput        string // MARKDOWN_HTML_INPUT: escape | strip | allow, default escape
	AllowUnsafeLinks bool   // MARKDOWN_ALLOW_UNSAFE_LINKS: keep javascript:/vbscript:/file:/non-image data: links
	Permalink        Permalink
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{HTMLInput: Escape, Permalink: Permalink{Symbol: "#", HTMLClass: "md-anchor"}}
}

// Markdown is the renderer.
type Markdown struct {
	configure []func(cfg *Config)
	config    Config
	once      sync.Once
	plain     goldmark.Markdown
	permalink goldmark.Markdown
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Markdown {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Markdown{configure: configure, config: cfg}
}

// WithConfig returns a renderer with cfg as is.
func WithConfig(cfg Config) *Markdown { return &Markdown{config: cfg} }

// Register reads MARKDOWN_*.
func (m *Markdown) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.HTMLInput = env.String("MARKDOWN_HTML_INPUT", cfg.HTMLInput)
	cfg.AllowUnsafeLinks = env.Bool("MARKDOWN_ALLOW_UNSAFE_LINKS", false)
	for _, c := range m.configure {
		c(&cfg)
	}
	switch cfg.HTMLInput {
	case Escape, Strip, Allow:
	default:
		return fmt.Errorf("markdown: MARKDOWN_HTML_INPUT is %q, want escape, strip or allow", cfg.HTMLInput)
	}
	m.config = cfg
	m.once = sync.Once{}
	app.Services(m)
	return nil
}

// From resolves the registered renderer.
func From(ctx context.Context) *Markdown { return laravel.ServicesOf[*Markdown](ctx) }

// Render turns Markdown into HTML, with heading permalinks when asked.
func (m *Markdown) Render(source string, headingPermalinks bool) string {
	m.once.Do(func() {
		m.plain, m.permalink = m.build(false), m.build(true)
	})
	md := m.plain
	if headingPermalinks {
		md = m.permalink
	}
	var out bytes.Buffer
	_ = md.Convert([]byte(source), &out) // ponytail: writing to a bytes.Buffer can't fail
	return out.String()
}

func (m *Markdown) build(permalinks bool) goldmark.Markdown {
	r := &nodes{config: m.config, permalinks: permalinks}
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Footnote),
		goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(r, 100))),
		// Unsafe: raw HTML and links are handled by nodes, per config.
		goldmark.WithRendererOptions(gmhtml.WithUnsafe(), renderer.WithNodeRenderers(util.Prioritized(r, 100))),
	)
}

// nodes blanks unsafe links, assigns heading ids, and renders raw HTML and headings.
type nodes struct {
	config     Config
	permalinks bool
}

func (r *nodes) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	seen := map[string]int{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			n.Destination = r.safe(n.Destination)
		case *ast.Image:
			n.Destination = r.safe(n.Destination)
		case *ast.Heading:
			if r.permalinks {
				id := Slug(plainText(n, source))
				if r.config.Permalink.IDPrefix != "" {
					id = r.config.Permalink.IDPrefix + "-" + id
				}
				if seen[id]++; seen[id] > 1 {
					id = fmt.Sprintf("%s-%d", id, seen[id]-1)
				}
				n.SetAttributeString("data-permalink", id)
			}
		}
		return ast.WalkContinue, nil
	})
}

func (r *nodes) safe(url []byte) []byte {
	if !r.config.AllowUnsafeLinks && gmhtml.IsDangerousURL(bytes.ToLower(bytes.TrimSpace(url))) {
		return nil
	}
	return url
}

func (r *nodes) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindRawHTML, r.rawHTML)
	reg.Register(ast.KindHTMLBlock, r.htmlBlock)
	if r.permalinks {
		reg.Register(ast.KindHeading, r.heading)
	}
}

func (r *nodes) write(w util.BufWriter, raw []byte) {
	switch r.config.HTMLInput {
	case Allow:
		_, _ = w.Write(raw)
	case Escape:
		_, _ = w.WriteString(html.EscapeString(string(raw)))
	}
}

func (r *nodes) rawHTML(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		segments := n.(*ast.RawHTML).Segments
		for i := range segments.Len() {
			segment := segments.At(i)
			r.write(w, segment.Value(source))
		}
	}
	return ast.WalkSkipChildren, nil
}

func (r *nodes) htmlBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	block := n.(*ast.HTMLBlock)
	var raw bytes.Buffer
	lines := block.Lines()
	for i := range lines.Len() {
		line := lines.At(i)
		raw.Write(line.Value(source))
	}
	if block.HasClosure() {
		raw.Write(block.ClosureLine.Value(source))
	}
	if r.config.HTMLInput == Escape {
		_, _ = w.WriteString("<p>" + strings.TrimRight(html.EscapeString(raw.String()), "\n") + "</p>\n")
		return ast.WalkContinue, nil
	}
	r.write(w, raw.Bytes())
	return ast.WalkContinue, nil
}

func (r *nodes) heading(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	h := n.(*ast.Heading)
	if !entering {
		_, _ = fmt.Fprintf(w, "</h%d>\n", h.Level)
		return ast.WalkContinue, nil
	}
	id, _ := h.AttributeString("data-permalink")
	slug := html.EscapeString(fmt.Sprint(id))
	p := r.config.Permalink
	_, _ = fmt.Fprintf(w, `<h%d><a id="%s" href="#%s" class="%s" aria-hidden="true" title="Permalink">%s</a>`,
		h.Level, slug, slug, html.EscapeString(p.HTMLClass), html.EscapeString(p.Symbol))
	return ast.WalkContinue, nil
}

// plainText is the text of n's descendants (code spans included).
func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch c := c.(type) {
			case *ast.Text:
				b.Write(c.Segment.Value(source))
			case *ast.String:
				b.Write(c.Value)
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// Slug is the heading slug: lowercase, letters/digits/hyphens kept, whitespace → -.
func Slug(text string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(strings.TrimSpace(text)) {
		switch {
		case unicode.IsLetter(c) || unicode.IsDigit(c) || c == '-':
			b.WriteRune(c)
		case unicode.IsSpace(c) && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	return b.String()
}
