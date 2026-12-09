// Package cms is a backend CMS for Laravel for Go: translatable pages and posts, a category tree
// and tags, threaded comments with moderation, revisions taken before every update, SEO
// metadata, media collections, navigation menus and a cms:generate-sitemap command. No routes
// or UI: the app (or an admin panel) builds on the models and functions here.
package cms

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	laravel "go.laravel.com"
)

// PageStatus is a page's publishing state.
type PageStatus string

const (
	PageDraft     PageStatus = "draft"
	PagePublished PageStatus = "published"
)

// PostStatus is a post's publishing state.
type PostStatus string

const (
	PostDraft     PostStatus = "draft"
	PostPublished PostStatus = "published"
	PostScheduled PostStatus = "scheduled"
)

// CommentStatus is a comment's moderation state.
type CommentStatus string

const (
	CommentPending  CommentStatus = "pending"
	CommentApproved CommentStatus = "approved"
	CommentSpam     CommentStatus = "spam"
)

// Translations is the value of a translatable column: a JSON locale → text map, stored exactly
// as spatie/laravel-translatable stores it ({"en": "..", "pt_BR": ".."}), so a database shared
// with the PHP app reads the same.
type Translations map[string]string

// T builds Translations from locale, text pairs: T("en", "Home", "pt", "Início").
func T(pairs ...string) Translations {
	t := Translations{}
	for i := 0; i+1 < len(pairs); i += 2 {
		t[pairs[i]] = pairs[i+1]
	}
	return t
}

// Get is the text stored for exactly locale.
func (t Translations) Get(locale string) (string, bool) {
	v, ok := t[locale]
	return v, ok
}

// Set stores value for locale (on a nil map, use T or make first).
func (t Translations) Set(locale, value string) Translations {
	t[locale] = value
	return t
}

// Forget removes locale.
func (t Translations) Forget(locale string) Translations {
	delete(t, locale)
	return t
}

// Locales are the locales that have a value, sorted.
func (t Translations) Locales() []string { return slices.Sorted(maps.Keys(t)) }

// TranslateWith is locale, else fallback, else any non-empty value (by locale order).
func (t Translations) TranslateWith(locale, fallback string) string {
	if v := t[locale]; v != "" {
		return v
	}
	if v := t[fallback]; v != "" {
		return v
	}
	for _, l := range t.Locales() {
		if v := t[l]; v != "" {
			return v
		}
	}
	return ""
}

// Translate is TranslateWith the configured APP_FALLBACK_LOCALE.
func (t Translations) Translate(ctx context.Context, locale string) string {
	return t.TranslateWith(locale, From(ctx).config.FallbackLocale)
}

// Value stores the map as JSON.
func (t Translations) Value() (driver.Value, error) {
	if t == nil {
		return "{}", nil
	}
	b, err := json.Marshal(map[string]string(t))
	return string(b), err
}

// Scan reads the JSON map.
func (t *Translations) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		*t = nil
		return nil
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("cms: cannot scan %T into Translations", src)
	}
	m := map[string]string{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	*t = m
	return nil
}

// Ref points at a row of any model: its morph type and key.
type Ref struct {
	Type string
	ID   int64
}

// Morphable is a model the CMS relations can point at. The package's models return their PHP
// class names, so rows the PHP package wrote resolve the same; implement it on app models to
// comment on, tag or link them.
type Morphable interface{ Morph() Ref }

// MediaCollection is a media collection: Single keeps only the latest file; Accepts lists the
// MIME types (exact matches, empty = anything).
type MediaCollection struct {
	Name    string
	Single  bool
	Accepts []string
}

// Config is the package config.
type Config struct {
	// Locales: APP_AVAILABLE_LOCALES (comma list), else [Locale].
	Locales []string
	// Locale (APP_LOCALE, default "en") is the locale the sitemap reads slugs in.
	Locale string
	// FallbackLocale (APP_FALLBACK_LOCALE, default "en") is used when a translation is missing.
	FallbackLocale string
	// SitemapPath (CMS_SITEMAP_PATH), default "public/sitemap.xml".
	SitemapPath string
	// SitemapPageURL (CMS_SITEMAP_PAGE_URL, default "/{slug}") and SitemapPostURL
	// (CMS_SITEMAP_POST_URL, default "/blog/{slug}"); "" (env "false") leaves them out.
	SitemapPageURL, SitemapPostURL string
	// MediaDisk (CMS_MEDIA_DISK), default "public".
	MediaDisk string
	// MediaCollections: featured_image (single file) and gallery, both images only.
	MediaCollections []MediaCollection
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	images := []string{"image/jpeg", "image/png", "image/webp", "image/gif", "image/svg+xml"}
	return Config{
		Locales: []string{"en"}, Locale: "en", FallbackLocale: "en",
		SitemapPath: "public/sitemap.xml", SitemapPageURL: "/{slug}", SitemapPostURL: "/blog/{slug}",
		MediaDisk: "public",
		MediaCollections: []MediaCollection{
			{Name: "featured_image", Single: true, Accepts: images},
			{Name: "gallery", Accepts: slices.Clone(images)},
		},
	}
}

// Package registers the migration and cms:generate-sitemap.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package {
	p := &Package{configure: configure, config: DefaultConfig()}
	for _, c := range configure {
		c(&p.config)
	}
	return p
}

// Register reads the env and adds the service, the migration and the command.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Locale = env.String("APP_LOCALE", cfg.Locale)
	cfg.Locales = []string{cfg.Locale}
	if locales := splitList(env.String("APP_AVAILABLE_LOCALES", "")); len(locales) > 0 {
		cfg.Locales = locales
	}
	cfg.FallbackLocale = env.String("APP_FALLBACK_LOCALE", cfg.FallbackLocale)
	cfg.SitemapPath = env.String("CMS_SITEMAP_PATH", cfg.SitemapPath)
	cfg.SitemapPageURL = template(env.String("CMS_SITEMAP_PAGE_URL", cfg.SitemapPageURL))
	cfg.SitemapPostURL = template(env.String("CMS_SITEMAP_POST_URL", cfg.SitemapPostURL))
	cfg.MediaDisk = env.String("CMS_MEDIA_DISK", cfg.MediaDisk)
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Migrations(Migrations...)
	app.Commands(&GenerateSitemapCommand{})
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// Config is the resolved config.
func (p *Package) Config() Config { return p.config }

func template(v string) string {
	if strings.EqualFold(v, "false") {
		return ""
	}
	return v
}

func splitList(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
