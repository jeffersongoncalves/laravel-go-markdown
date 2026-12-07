![Laravel Go Markdown](banners/laravel-go-markdown.png)

# Laravel Go Markdown

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-markdown?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-markdown/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-markdown/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-markdown/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-markdown?style=flat-square)](LICENSE.md)

GitHub-flavoured Markdown rendering for [Laravel for Go](https://go.laravel.com), built on [goldmark](https://github.com/yuin/goldmark):

- tables, strikethrough, task lists, autolinks and footnotes;
- raw HTML escaped (default), stripped or allowed;
- unsafe link schemes (`javascript:`, `vbscript:`, `file:`, non-image `data:`) blanked;
- optional heading permalinks with unique ids;
- `language-*` classes on fenced code for client-side highlighting.

Go port of [jeffersongoncalves/laravel-markdown](https://github.com/jeffersongoncalves/laravel-markdown). Server-side syntax highlighting and the `@markdown` Blade directive aren't ported.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-markdown
```

```go
import markdown "github.com/jeffersongoncalves/laravel-go-markdown"

laravel.Options{
	Packages: []laravel.Package{markdown.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `MARKDOWN_HTML_INPUT` | `escape` | `escape`, `strip` or `allow` (trusted input only) |
| `MARKDOWN_ALLOW_UNSAFE_LINKS` | `false` | Keep `javascript:` and friends |

An unknown `MARKDOWN_HTML_INPUT` stops startup with an error.

Permalink markup, in code:

```go
markdown.New(func(cfg *markdown.Config) {
	cfg.Permalink = markdown.Permalink{Symbol: "¶", HTMLClass: "anchor", IDPrefix: "content"}
})
```

## Usage

```go
html := markdown.From(r).Render(post.Body, false)
html := markdown.From(r).Render(doc.Body, true) // heading permalinks
```

With permalinks, `## Getting Started` renders as:

```html
<h2><a id="getting-started" href="#getting-started" class="md-anchor" aria-hidden="true" title="Permalink">#</a>Getting Started</h2>
```

A repeated heading gets `-1`, `-2`...; `markdown.Slug` is exported.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
