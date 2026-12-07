package markdown_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	md "github.com/jeffersongoncalves/laravel-go-markdown"
)

func contains(t *testing.T, html string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(html, w) {
			t.Errorf("missing %s in:\n%s", w, html)
		}
	}
}

func lacks(t *testing.T, html string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(html, u) {
			t.Errorf("unexpected %s in:\n%s", u, html)
		}
	}
}

const source = "# Title\n\n<b>raw</b> ~~old~~\n\n<div>block</div>\n\n| a |\n|---|\n| 1 |\n"

func TestGFMAndHTMLInputModes(t *testing.T) {
	escaped := md.New().Render(source, false)
	contains(t, escaped, "<h1>Title</h1>", "&lt;b&gt;raw&lt;/b&gt;", "&lt;div&gt;block&lt;/div&gt;", "<del>old</del>", "<table>")

	strip := md.New(func(cfg *md.Config) { cfg.HTMLInput = md.Strip }).Render(source, false)
	lacks(t, strip, "raw</b>", "<div>", "&lt;b&gt;")
	contains(t, strip, "<del>old</del>")

	allow := md.New(func(cfg *md.Config) { cfg.HTMLInput = md.Allow }).Render(source, false)
	contains(t, allow, "<b>raw</b>", "<div>block</div>")
}

func TestUnsafeLinksAreBlanked(t *testing.T) {
	html := md.New().Render("[a](javascript:alert(1)) [b](https://x.y) ![c](data:image/png;base64,AA) ![d](data:text/html,x) [e](JavaScript:x)", false)
	lacks(t, html, "javascript:", "JavaScript:", "data:text/html")
	contains(t, html, `href="https://x.y"`, "data:image/png;base64,AA")

	allowed := md.New(func(cfg *md.Config) { cfg.AllowUnsafeLinks = true })
	contains(t, allowed.Render("[a](javascript:x)", false), "javascript:x")
}

func TestHeadingPermalinksAreUnique(t *testing.T) {
	html := md.New().Render("## Getting Started\n\n## Getting Started\n\n### `code` here", true)
	contains(t, html,
		`<h2><a id="getting-started" href="#getting-started" class="md-anchor" aria-hidden="true" title="Permalink">#</a>Getting Started</h2>`,
		`id="getting-started-1"`, `id="code-here"`, "<code>code</code> here")

	prefixed := md.New(func(cfg *md.Config) { cfg.Permalink.IDPrefix = "content" })
	contains(t, prefixed.Render("# Hi", true), `id="content-hi"`)
	contains(t, md.New().Render("# Hi", false), "<h1>Hi</h1>")
	if got := md.Slug("Olá, Mundo!"); got != "olá-mundo" {
		t.Errorf("Slug = %q", got)
	}
}

func TestFencedCodeKeepsTheLanguageClass(t *testing.T) {
	contains(t, md.New().Render("```go\nfunc main() {}\n```", false), `<code class="language-go">`)
}

func TestRegisterReadsEnv(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{md.New()}},
		laraveltest.Env(map[string]string{"MARKDOWN_HTML_INPUT": "allow"}))
	contains(t, md.From(client.Context()).Render("<b>x</b>", false), "<b>x</b>")
}
