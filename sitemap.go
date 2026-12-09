package cms

import (
	"context"
	"encoding/xml"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/urls"
)

// Replaces spatie/laravel-sitemap: the <urlset> of published pages and posts, written by hand.

func location(ctx context.Context, template string, slug Translations, cfg Config) string {
	p := strings.ReplaceAll(template, "{slug}", strings.TrimLeft(slug.TranslateWith(cfg.Locale, cfg.FallbackLocale), "/"))
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		return p
	}
	return urls.To(ctx, p)
}

// SitemapXML is the sitemap of every published page and post (lastmod = updated_at), with the
// URL templates of the config ({slug} in the app locale).
func SitemapXML(ctx context.Context) (string, error) {
	cfg := From(ctx).config
	type entry struct {
		loc     string
		lastmod time.Time
	}
	var entries []entry
	if cfg.SitemapPageURL != "" {
		pages, err := model.Query[Page]().Scope(PublishedPages).OrderBy("id").Get(ctx)
		if err != nil {
			return "", err
		}
		for _, p := range pages {
			entries = append(entries, entry{location(ctx, cfg.SitemapPageURL, p.Slug, cfg), p.UpdatedAt})
		}
	}
	if cfg.SitemapPostURL != "" {
		posts, err := model.Query[Post]().Scope(PublishedPosts).OrderBy("id").Get(ctx)
		if err != nil {
			return "", err
		}
		for _, p := range posts {
			entries = append(entries, entry{location(ctx, cfg.SitemapPostURL, p.Slug, cfg), p.UpdatedAt})
		}
	}
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, e := range entries {
		b.WriteString("  <url>\n    <loc>")
		_ = xml.EscapeText(&b, []byte(e.loc))
		fmt.Fprintf(&b, "</loc>\n    <lastmod>%s</lastmod>\n    <changefreq>daily</changefreq>\n    <priority>0.8</priority>\n  </url>\n",
			e.lastmod.UTC().Format("2006-01-02T15:04:05+00:00"))
	}
	b.WriteString("</urlset>\n")
	return b.String(), nil
}

// GenerateSitemap writes SitemapXML to path ("" = the configured CMS_SITEMAP_PATH) and returns
// the path written.
func GenerateSitemap(ctx context.Context, path string) (string, error) {
	if path == "" {
		path = From(ctx).config.SitemapPath
	}
	body, err := SitemapXML(ctx)
	if err != nil {
		return "", err
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	return path, os.WriteFile(path, []byte(body), 0o644)
}

// GenerateSitemapCommand is cms:generate-sitemap [--path=].
type GenerateSitemapCommand struct{ path string }

func (*GenerateSitemapCommand) Name() string { return "cms:generate-sitemap" }
func (*GenerateSitemapCommand) Description() string {
	return "Generate sitemap.xml from published pages and posts"
}
func (c *GenerateSitemapCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.path, "path", "", "Output path, defaults to CMS_SITEMAP_PATH")
}
func (c *GenerateSitemapCommand) Run(ctx context.Context, out *console.Console) error {
	path, err := GenerateSitemap(ctx, c.path)
	if err != nil {
		return err
	}
	out.Info("Sitemap generated at " + path)
	return nil
}
