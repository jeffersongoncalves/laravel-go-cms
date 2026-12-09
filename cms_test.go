package cms_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	cms "github.com/jeffersongoncalves/laravel-go-cms"
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func eq[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func newApp(t *testing.T, env map[string]string) (*laraveltest.Client, context.Context) {
	t.Helper()
	vars := map[string]string{"DATABASE_URL": "sqlite::memory:", "APP_URL": "https://example.com"}
	maps.Copy(vars, env)
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{cms.New()},
	}, laraveltest.Env(vars), laraveltest.RefreshDatabase, laraveltest.FakeDisk("local"))
	return client, client.Context()
}

func page(t *testing.T, ctx context.Context, title string, status cms.PageStatus, parent *int64) cms.Page {
	t.Helper()
	p := cms.Page{Title: cms.T("en", title), Slug: cms.T("en", strings.ToLower(title)),
		Body: cms.T("en", "<p>body</p>"), Status: status, ParentID: parent}
	ok(t, model.Create(ctx, &p))
	return p
}

func post(t *testing.T, ctx context.Context, title string, status cms.PostStatus) cms.Post {
	t.Helper()
	p := cms.Post{Title: cms.T("en", title), Slug: cms.T("en", strings.ToLower(title)),
		Body: cms.T("en", "<p>body</p>"), Status: status}
	ok(t, model.Create(ctx, &p))
	return p
}

func count[T any](t *testing.T, ctx context.Context, q *model.Builder[T]) int {
	t.Helper()
	n, err := q.Count(ctx)
	ok(t, err)
	return n
}

func status(err error) int {
	var s interface{ StatusCode() int }
	if errors.As(err, &s) {
		return s.StatusCode()
	}
	return 0
}

func TestTranslationsFallBackToTheFallbackThenAnyValue(t *testing.T) {
	tr := cms.T("en", "Home", "pt", "Início", "de", "")
	eq(t, tr.TranslateWith("pt", "en"), "Início")
	eq(t, tr.TranslateWith("de", "en"), "Home")
	eq(t, tr.TranslateWith("fr", "es"), "Home")
	eq(t, cms.Translations{}.TranslateWith("en", "en"), "")
	eq(t, tr.Locales(), []string{"de", "en", "pt"})
	v, err := tr.Value()
	ok(t, err)
	eq(t, v.(string), `{"de":"","en":"Home","pt":"Início"}`)
}

func TestConfigReadsTheAppLocales(t *testing.T) {
	_, ctx := newApp(t, map[string]string{"APP_AVAILABLE_LOCALES": "en, pt_BR",
		"APP_FALLBACK_LOCALE": "pt_BR", "CMS_SITEMAP_POST_URL": "false"})
	cfg := cms.From(ctx).Config()
	eq(t, cfg.Locales, []string{"en", "pt_BR"})
	eq(t, cfg.FallbackLocale, "pt_BR")
	eq(t, cfg.SitemapPostURL, "")
	eq(t, cfg.MediaCollections, cms.DefaultConfig().MediaCollections)
	eq(t, cms.T("pt_BR", "Olá", "en", "").Translate(ctx, "en"), "Olá")
}

func TestPagesStoreTranslationsNestAndScopePublished(t *testing.T) {
	_, ctx := newApp(t, nil)
	home := cms.Page{Title: cms.T("en", "Home", "pt", "Início"), Slug: cms.T("en", "home", "pt", "inicio"),
		Body: cms.T("en", "")}
	ok(t, model.Create(ctx, &home))
	fresh, err := model.Find[cms.Page](ctx, home.ID)
	ok(t, err)
	eq(t, fresh.Title.Translate(ctx, "pt"), "Início")
	eq(t, fresh.Title.Translate(ctx, "fr"), "Home")
	eq(t, fresh.Status, cms.PageDraft)

	child := page(t, ctx, "About", cms.PageDraft, &home.ID)
	eq(t, count(t, ctx, home.Children()), 1)
	parent, err := child.Parent(ctx)
	ok(t, err)
	eq(t, parent.ID, home.ID)

	page(t, ctx, "Live", cms.PagePublished, nil)
	later := page(t, ctx, "Later", cms.PagePublished, nil)
	ok(t, model.Update(ctx, &later, db.Values{"published_at": date.Now(ctx).Add(2 * time.Hour)}))
	eq(t, count(t, ctx, model.Query[cms.Page]().Scope(cms.PublishedPages)), 1)
}

func TestPostsScopePublishedAndAttachCategoriesAndTags(t *testing.T) {
	_, ctx := newApp(t, nil)
	post(t, ctx, "Draft", cms.PostDraft)
	post(t, ctx, "Scheduled", cms.PostScheduled)
	p := post(t, ctx, "Live", cms.PostPublished)
	eq(t, count(t, ctx, model.Query[cms.Post]().Scope(cms.PublishedPosts)), 1)

	category := cms.Category{Name: cms.T("en", "News"), Slug: cms.T("en", "news")}
	ok(t, model.Create(ctx, &category))
	tag := cms.Tag{Name: cms.T("en", "Laravel", "pt", "Laravel"), Slug: cms.T("en", "laravel")}
	ok(t, model.Create(ctx, &tag))
	owner := p.Morph()
	ok(t, owner.AttachCategory(ctx, category.ID))
	ok(t, owner.AttachTag(ctx, tag.ID))
	if owner.AttachTag(ctx, tag.ID) == nil {
		t.Fatal("attaching twice must fail")
	}
	categories, err := owner.Categories(ctx)
	ok(t, err)
	eq(t, len(categories), 1)
	tags, err := owner.Tags(ctx)
	ok(t, err)
	eq(t, tags[0].Name["en"], "Laravel")
	ok(t, owner.DetachTag(ctx, tag.ID))
	tags, err = owner.Tags(ctx)
	ok(t, err)
	eq(t, len(tags), 0)
}

func TestCategoriesBuildATree(t *testing.T) {
	_, ctx := newApp(t, nil)
	parent := cms.Category{Name: cms.T("en", "Parent"), Slug: cms.T("en", "parent")}
	ok(t, model.Create(ctx, &parent))
	child := cms.Category{ParentID: &parent.ID, Name: cms.T("en", "Child"), Slug: cms.T("en", "child")}
	ok(t, model.Create(ctx, &child))
	eq(t, count(t, ctx, parent.Children()), 1)
	got, err := child.Parent(ctx)
	ok(t, err)
	eq(t, got.ID, parent.ID)
}

func TestCommentsThreadAndScopeApproved(t *testing.T) {
	_, ctx := newApp(t, nil)
	owner := post(t, ctx, "Hello", cms.PostPublished).Morph()
	jane, mail := "Jane", "jane@example.com"
	comment, err := owner.AddComment(ctx, cms.Comment{AuthorName: &jane, AuthorEmail: &mail,
		Body: "Great post!", Status: cms.CommentApproved})
	ok(t, err)
	_, err = owner.AddComment(ctx, cms.Comment{Body: "buy now", Status: cms.CommentSpam})
	ok(t, err)
	reply, err := owner.AddComment(ctx, cms.Comment{ParentID: &comment.ID, Body: "I agree",
		Status: cms.CommentApproved})
	ok(t, err)
	eq(t, count(t, ctx, owner.Comments()), 3)
	eq(t, count(t, ctx, owner.ApprovedComments()), 2)
	eq(t, count(t, ctx, comment.Replies()), 1)
	parent, err := reply.Parent(ctx)
	ok(t, err)
	eq(t, parent.ID, comment.ID)
	eq(t, comment.Commentable(), owner)
	eq(t, comment.Commentable().Type, `JeffersonGoncalves\Cms\Models\Post`)
}

func TestRevisionsSnapshotThePreviousStateAndRestoreIt(t *testing.T) {
	_, ctx := newApp(t, nil)
	p := post(t, ctx, "Original title", cms.PostDraft)
	ok(t, model.Update(ctx, &p, db.Values{"title": cms.T("en", "Updated title")}))
	owner := p.Morph()
	eq(t, count(t, ctx, owner.Revisions()), 1)
	revision, err := owner.Revisions().First(ctx)
	ok(t, err)
	eq(t, revision.Data.V["title"], any(map[string]any{"en": "Original title"}))
	if _, has := revision.Data.V["body"]; has {
		t.Fatal("unchanged body must not be stored")
	}
	eq(t, revision.Revisionable(), owner)

	ok(t, p.RestoreRevision(ctx, revision.ID))
	fresh, err := model.Find[cms.Post](ctx, p.ID)
	ok(t, err)
	eq(t, fresh.Title["en"], "Original title")
	eq(t, count(t, ctx, owner.Revisions()), 2)

	err = p.RestoreRevision(ctx, revision.ID+999)
	if !db.IsNotFound(err) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestNoRevisionWhenTrackedFieldsAreUnchanged(t *testing.T) {
	_, ctx := newApp(t, nil)
	pg := page(t, ctx, "Same", cms.PageDraft, nil)
	ok(t, model.Update(ctx, &pg, db.Values{"title": cms.T("en", "Same")}))
	eq(t, count(t, ctx, pg.Morph().Revisions()), 0)

	ok(t, model.Update(ctx, &pg, db.Values{"status": cms.PagePublished}))
	revision, err := pg.Morph().Revisions().First(ctx)
	ok(t, err)
	eq(t, revision.Data.V["status"], any("draft"))
}

func TestSeoIsFilledAndReplacedThroughTheMorph(t *testing.T) {
	_, ctx := newApp(t, nil)
	owner := post(t, ctx, "Hello", cms.PostDraft).Morph()
	seo, err := owner.Seo(ctx)
	ok(t, err)
	if seo != nil {
		t.Fatal("no seo yet")
	}
	title, desc, canonical := cms.T("en", "Custom title"), cms.T("en", "Custom description"), "https://example.com/post"
	_, err = owner.FillSeo(ctx, cms.Seo{MetaTitle: &title, MetaDescription: &desc, CanonicalURL: &canonical})
	ok(t, err)
	seo, err = owner.Seo(ctx)
	ok(t, err)
	eq(t, seo.MetaTitle.Translate(ctx, "en"), "Custom title")
	eq(t, *seo.CanonicalURL, canonical)
	eq(t, seo.Seoable(), owner)

	other := cms.T("en", "New")
	_, err = owner.FillSeo(ctx, cms.Seo{MetaTitle: &other})
	ok(t, err)
	again, err := owner.Seo(ctx)
	ok(t, err)
	eq(t, again.ID, seo.ID)
	if again.CanonicalURL != nil {
		t.Fatal("canonical url must be cleared")
	}
}

func TestMenusOrderRootItemsNestChildrenAndLinkModels(t *testing.T) {
	_, ctx := newApp(t, nil)
	menu := cms.Menu{Name: "Main", Slug: "main"}
	ok(t, model.Create(ctx, &menu))
	item := func(label, url string, order int, parent *int64) cms.MenuItem {
		i := cms.MenuItem{MenuID: menu.ID, Label: cms.T("en", label), URL: &url, Order: order, ParentID: parent}
		ok(t, model.Create(ctx, &i))
		return i
	}
	second := item("Second", "/second", 2, nil)
	first := item("First", "/first", 1, nil)
	child := item("Child", "/first/child", 1, &first.ID)
	eq(t, first.Target, "_self")

	roots, err := menu.RootItems().Pluck[int64](ctx, "id")
	ok(t, err)
	eq(t, roots, []int64{first.ID, second.ID})
	children, err := first.Children().Pluck[int64](ctx, "id")
	ok(t, err)
	eq(t, children, []int64{child.ID})
	parent, err := child.Parent(ctx)
	ok(t, err)
	eq(t, parent.ID, first.ID)
	m, err := child.Menu(ctx)
	ok(t, err)
	eq(t, m.ID, menu.ID)

	linked := item("Linked", "", 0, nil)
	if linked.Linkable() != nil {
		t.Fatal("not linked yet")
	}
	target := menu.Morph()
	ok(t, linked.LinkTo(ctx, &target))
	fresh, err := model.Find[cms.MenuItem](ctx, linked.ID)
	ok(t, err)
	eq(t, *fresh.Linkable(), target)
}

func TestMediaCollectionsKeepASingleFeaturedImageAndManyGalleryFiles(t *testing.T) {
	_, ctx := newApp(t, map[string]string{"CMS_MEDIA_DISK": "local"})
	disk := storage.Use("local")
	owner := post(t, ctx, "Gallery", cms.PostDraft).Morph()

	first, err := owner.AddMedia(ctx, "featured_image", "first.jpg", []byte("one"))
	ok(t, err)
	second, err := owner.AddMedia(ctx, "featured_image", "second.jpg", []byte("two"))
	ok(t, err)
	eq(t, count(t, ctx, owner.Media("featured_image")), 1)
	featured, err := owner.FirstMedia(ctx, "featured_image")
	ok(t, err)
	eq(t, featured.FileName, "second.jpg")
	eq(t, featured.MimeType, "image/jpeg")
	eq(t, featured.Size, int64(3))
	exists, err := disk.Exists(ctx, *first.Path)
	ok(t, err)
	eq(t, exists, false)
	exists, err = disk.Exists(ctx, *second.Path)
	ok(t, err)
	eq(t, exists, true)

	_, err = owner.AddMedia(ctx, "gallery", "one.png", []byte("1"))
	ok(t, err)
	_, err = owner.AddMedia(ctx, "gallery", "two.webp", []byte("2"))
	ok(t, err)
	eq(t, count(t, ctx, owner.Media("gallery")), 2)

	_, err = owner.AddMedia(ctx, "gallery", "notes.pdf", []byte("%PDF"))
	eq(t, status(err), 422)
	_, err = owner.AddMedia(ctx, "attachments", "notes.pdf", []byte("%PDF"))
	ok(t, err)

	gallery, err := owner.Media("gallery").Get(ctx)
	ok(t, err)
	ok(t, gallery[0].Remove(ctx))
	eq(t, count(t, ctx, owner.Media("gallery")), 1)
}

func TestSitemapListsPublishedPagesAndPosts(t *testing.T) {
	client, ctx := newApp(t, nil)
	page(t, ctx, "About & Us", cms.PagePublished, nil)
	page(t, ctx, "Hidden", cms.PageDraft, nil)
	post(t, ctx, "Hello", cms.PostPublished)
	post(t, ctx, "Soon", cms.PostScheduled)

	body, err := cms.SitemapXML(ctx)
	ok(t, err)
	for _, want := range []string{`<?xml version="1.0" encoding="UTF-8"?>`,
		"<loc>https://example.com/about &amp; us</loc>", "<loc>https://example.com/blog/hello</loc>"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in\n%s", want, body)
		}
	}
	if strings.Contains(body, "hidden") || strings.Contains(body, "soon") {
		t.Fatal("unpublished content in the sitemap")
	}
	eq(t, strings.Count(body, "<lastmod>"), 2)

	out := filepath.Join(t.TempDir(), "public", "sitemap.xml")
	client.CommandArgs([]string{"cms:generate-sitemap", "--path", out}).
		AssertSuccessful().
		AssertErrorOutputContains("Sitemap generated at")
	written, err := os.ReadFile(out)
	ok(t, err)
	if !strings.Contains(string(written), "<urlset") {
		t.Fatal("sitemap not written")
	}
}
