![Laravel Go CMS](banners/laravel-go-cms.png)

# Laravel Go CMS

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-cms?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cms/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-cms/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cms/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-cms?style=flat-square)](LICENSE.md)

A backend CMS for [Laravel for Go](https://go.laravel.com). It covers:

- **Pages** (a parent/child tree) and **posts**, with translatable title, slug, body and excerpt, a status and a published scope.
- **Categories** (a tree) and **tags**, attached to any model.
- **Comments** on any model, threaded, with moderation (`pending`, `approved`, `spam`).
- **Revisions:** before every update of a page or post, the previous values of the changed columns are stored; `RestoreRevision` writes them back.
- **SEO metadata** (translatable title and description, image, canonical URL) for any model.
- **Media collections** (`featured_image` keeps one file, `gallery` many) for any model, stored on a storage disk.
- **Navigation menus** with ordered, nested items that point at a URL or at any model.
- **A sitemap** of published pages and posts: `cms:generate-sitemap`.

Backend only: models, migrations and functions, no routes or UI.

Go port of [jeffersongoncalves/laravel-cms](https://github.com/jeffersongoncalves/laravel-cms) (and of its Rust port, [laravel-rust-cms](https://github.com/jeffersongoncalves/laravel-rust-cms)).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-cms
```

```go
import cms "github.com/jeffersongoncalves/laravel-go-cms"

laravel.Options{
	Packages: []laravel.Package{cms.New()},
}
```

Run `migrate`. The tables are prefixed with `cms_` and match the PHP package's (plus `cms_media`).

## Configuration

| Env | Default |
|---|---|
| `APP_AVAILABLE_LOCALES` | `APP_LOCALE` (comma separated): the content locales |
| `APP_LOCALE` | `en`: the locale the sitemap reads slugs in |
| `APP_FALLBACK_LOCALE` | `en`: used when a translation is missing |
| `CMS_SITEMAP_PATH` | `public/sitemap.xml` |
| `CMS_SITEMAP_PAGE_URL` | `/{slug}` (`false` leaves pages out) |
| `CMS_SITEMAP_POST_URL` | `/blog/{slug}` (`false` leaves posts out) |
| `CMS_MEDIA_DISK` | `public` |

Relative sitemap URLs are joined to `APP_URL`. Change anything in code, after the env: `cms.New(func(cfg *cms.Config) { cfg.MediaCollections = append(cfg.MediaCollections, cms.MediaCollection{Name: "files"}) })`.

## Usage

### Translations

Translatable columns are `cms.Translations` (`map[string]string`), stored as the same JSON map spatie/laravel-translatable writes (`{"en": "Home", "pt": "Início"}`), so a database shared with the PHP app reads the same.

```go
home := cms.Page{Title: cms.T("en", "Home", "pt", "Início"), Slug: cms.T("en", "home", "pt", "inicio"), Body: cms.T("en", "<p>Hi</p>")}
err := model.Create(ctx, &home)

home.Title["pt"]                 // "Início", exact locale
home.Title.Translate(ctx, "fr")  // "Home": fr → APP_FALLBACK_LOCALE → any non-empty value
home.Title.Locales()             // [en pt]
```

### Pages and posts

```go
live, err := model.Query[cms.Post]().Scope(cms.PublishedPosts).Get(ctx)   // published, published_at empty or past
children, err := home.Children().Get(ctx)
parent, err := page.Parent(ctx)
```

### Relations on any model

Categories, tags, comments, SEO and media hang off a `cms.Ref` (a `*_type` + `*_id` pair). The package's models return their PHP class names from `Morph()` (`JeffersonGoncalves\Cms\Models\Post`), so rows the PHP package wrote resolve the same. Give your own models a `Morph() cms.Ref` method to use them there too.

```go
ref := post.Morph()

err = ref.AttachCategory(ctx, category.ID)
err = ref.AttachTag(ctx, tag.ID)
categories, err := ref.Categories(ctx)
err = ref.DetachTag(ctx, tag.ID)

comment, err := ref.AddComment(ctx, cms.Comment{Body: "Great post!", Status: cms.CommentApproved})
approved, err := ref.ApprovedComments().Count(ctx)
replies, err := comment.Replies().Get(ctx)

title := cms.T("en", "Custom title")
seo, err := ref.FillSeo(ctx, cms.Seo{MetaTitle: &title})
```

### Revisions

Updating a page or post with `model.Update` / `model.Save` stores the previous values of the changed tracked columns (the PHP `$fillable` ones) in `cms_revisions`. Unchanged values store nothing.

```go
err = model.Update(ctx, &post, db.Values{"title": cms.T("en", "New title")})

revision, err := post.Morph().Revisions().First(ctx)   // newest first
revision.Data.V["title"]                                // {"en": "Old title"}
err = post.RestoreRevision(ctx, revision.ID)            // not found if it isn't this post's
```

Query updates (`model.Query[cms.Post]().Update`) run no hooks, so they take no revision.

### Media

```go
media, err := post.Morph().AddMedia(ctx, "featured_image", "cover.jpg", data)
url, err := media.URL(ctx)
gallery, err := post.Morph().Media("gallery").Get(ctx)
err = media.Remove(ctx)   // the file and the row
```

A `Single` collection keeps only the latest file; a type outside `Accepts` is a `422`. The type comes from the file extension.

### Menus

```go
menu := cms.Menu{Name: "Main", Slug: "main"}
err = model.Create(ctx, &menu)
roots, err := menu.RootItems().Get(ctx)   // by order
target := page.Morph()
err = item.LinkTo(ctx, &target)           // or any Morphable
item.Linkable()                           // *cms.Ref
```

### Sitemap

```bash
go run . cms:generate-sitemap
go run . cms:generate-sitemap --path=/var/www/public/sitemap.xml
```

Or `cms.SitemapXML(ctx)` for the XML, `cms.GenerateSitemap(ctx, "")` to write it.

## Differences from the PHP package

- **No spatie packages.** Translations are the same JSON column, without the model magic (`$page->title` in the app locale): call `Translate(ctx, locale)`. Media is a `cms_media` table of storage paths instead of spatie's `media` table, and there are **no image conversions** (the PHP `thumb` 300×300 crop). The sitemap XML is written by hand (same `loc`, `lastmod`, `changefreq`, `priority`).
- **Revisions** are taken by the model's `Updating` hook like in PHP, but `user_id` is not filled (there is no `auth()->id()` outside a request).
- **Polymorphic relations** are `Ref` methods (`post.Morph().Comments()`) instead of traits; the pivot tables and `*_type` values are the PHP ones.
- **No model swapping or table prefix setting:** the models are fixed and the prefix is `cms_`. No factories.
- **Sitemap URLs** are templates (`/blog/{slug}`) instead of closures in the config.
- `FillSeo` writes all four meta columns (a nil one clears it); PHP's `updateOrCreate` only writes the keys you pass.
- Failures are `error`s (`*db.NotFoundError` for a revision of another model, a `422` for a rejected media type), not `null`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
