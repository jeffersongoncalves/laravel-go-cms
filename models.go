package cms

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// Morph types: the PHP class names, so rows written by the PHP package resolve the same.
const (
	PageMorph     = `JeffersonGoncalves\Cms\Models\Page`
	PostMorph     = `JeffersonGoncalves\Cms\Models\Post`
	CategoryMorph = `JeffersonGoncalves\Cms\Models\Category`
	TagMorph      = `JeffersonGoncalves\Cms\Models\Tag`
	CommentMorph  = `JeffersonGoncalves\Cms\Models\Comment`
	MenuMorph     = `JeffersonGoncalves\Cms\Models\Menu`
	MenuItemMorph = `JeffersonGoncalves\Cms\Models\MenuItem`
)

// Page is a page. Revisions are taken before every update of a tracked column.
type Page struct {
	ID          int64        `json:"id"`
	ParentID    *int64       `json:"parent_id"`
	Title       Translations `json:"title"`
	Slug        Translations `json:"slug"`
	Body        Translations `json:"body"`
	Status      PageStatus   `json:"status" db:",default"`
	Order       int          `json:"order"`
	PublishedAt *time.Time   `json:"published_at"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// Post is a blog post. Revisions are taken before every update of a tracked column.
type Post struct {
	ID          int64         `json:"id"`
	AuthorID    *int64        `json:"author_id"`
	Title       Translations  `json:"title"`
	Slug        Translations  `json:"slug"`
	Excerpt     *Translations `json:"excerpt"`
	Body        Translations  `json:"body"`
	Status      PostStatus    `json:"status" db:",default"`
	PublishedAt *time.Time    `json:"published_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// Category is a node of the category tree.
type Category struct {
	ID        int64        `json:"id"`
	ParentID  *int64       `json:"parent_id"`
	Name      Translations `json:"name"`
	Slug      Translations `json:"slug"`
	Order     int          `json:"order"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// Tag is a tag.
type Tag struct {
	ID        int64        `json:"id"`
	Name      Translations `json:"name"`
	Slug      Translations `json:"slug"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// Comment is a comment on any Morphable model; replies point at their parent.
type Comment struct {
	ID              int64         `json:"id"`
	CommentableType string        `json:"commentable_type"`
	CommentableID   int64         `json:"commentable_id"`
	ParentID        *int64        `json:"parent_id"`
	UserID          *int64        `json:"user_id"`
	AuthorName      *string       `json:"author_name"`
	AuthorEmail     *string       `json:"author_email"`
	Body            string        `json:"body"`
	Status          CommentStatus `json:"status" db:",default"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// Revision holds the values a model's tracked columns had before an update.
type Revision struct {
	ID               int64                   `json:"id"`
	RevisionableType string                  `json:"revisionable_type"`
	RevisionableID   int64                   `json:"revisionable_id"`
	UserID           *int64                  `json:"user_id"`
	Data             db.JSON[map[string]any] `json:"data"`
	CreatedAt        time.Time               `json:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at"`
}

// Seo is the SEO metadata of a Morphable model (one row per model).
type Seo struct {
	ID              int64         `json:"id"`
	SeoableType     string        `json:"seoable_type"`
	SeoableID       int64         `json:"seoable_id"`
	MetaTitle       *Translations `json:"meta_title"`
	MetaDescription *Translations `json:"meta_description"`
	MetaImage       *string       `json:"meta_image"`
	CanonicalURL    *string       `json:"canonical_url" db:"canonical_url"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// Menu is a navigation menu.
type Menu struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Location  *string   `json:"location"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MenuItem is an entry of a menu: a URL or a link to any Morphable model.
type MenuItem struct {
	ID           int64        `json:"id"`
	MenuID       int64        `json:"menu_id"`
	ParentID     *int64       `json:"parent_id"`
	Label        Translations `json:"label"`
	URL          *string      `json:"url" db:"url"`
	LinkableType *string      `json:"linkable_type"`
	LinkableID   *int64       `json:"linkable_id"`
	Target       string       `json:"target" db:",default"`
	Order        int          `json:"order"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// Media is a file of a media collection (see Ref.AddMedia).
type Media struct {
	ID             int64     `json:"id"`
	ModelType      string    `json:"model_type"`
	ModelID        int64     `json:"model_id"`
	CollectionName string    `json:"collection_name"`
	Disk           string    `json:"disk"`
	Path           *string   `json:"path"`
	FileName       string    `json:"file_name"`
	MimeType       string    `json:"mime_type"`
	Size           int64     `json:"size"`
	OrderColumn    int       `json:"order_column"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Page) TableName() string     { return "cms_pages" }
func (Post) TableName() string     { return "cms_posts" }
func (Category) TableName() string { return "cms_categories" }
func (Tag) TableName() string      { return "cms_tags" }
func (Comment) TableName() string  { return "cms_comments" }
func (Revision) TableName() string { return "cms_revisions" }
func (Seo) TableName() string      { return "cms_seo_metas" }
func (Menu) TableName() string     { return "cms_menus" }
func (MenuItem) TableName() string { return "cms_menu_items" }
func (Media) TableName() string    { return "cms_media" }

func (p Page) Morph() Ref     { return Ref{PageMorph, p.ID} }
func (p Post) Morph() Ref     { return Ref{PostMorph, p.ID} }
func (c Category) Morph() Ref { return Ref{CategoryMorph, c.ID} }
func (t Tag) Morph() Ref      { return Ref{TagMorph, t.ID} }
func (c Comment) Morph() Ref  { return Ref{CommentMorph, c.ID} }
func (m Menu) Morph() Ref     { return Ref{MenuMorph, m.ID} }
func (m MenuItem) Morph() Ref { return Ref{MenuItemMorph, m.ID} }

// PublishedPages scopes pages to published ones whose published_at is empty or past.
func PublishedPages(q *model.Builder[Page]) *model.Builder[Page] {
	return q.WhereEq("status", PagePublished).WhereGroup(func(g *model.Builder[Page]) *model.Builder[Page] {
		return g.WhereNull("published_at").OrWhereGroup(func(h *model.Builder[Page]) *model.Builder[Page] {
			return h.WhereNowOrPast("published_at")
		})
	})
}

// PublishedPosts scopes posts to published ones whose published_at is empty or past.
func PublishedPosts(q *model.Builder[Post]) *model.Builder[Post] {
	return q.WhereEq("status", PostPublished).WhereGroup(func(g *model.Builder[Post]) *model.Builder[Post] {
		return g.WhereNull("published_at").OrWhereGroup(func(h *model.Builder[Post]) *model.Builder[Post] {
			return h.WhereNowOrPast("published_at")
		})
	})
}

func find[T any](ctx context.Context, id *int64) (*T, error) {
	if id == nil {
		return nil, nil
	}
	m, err := model.Find[T](ctx, *id)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Parent is the parent page (nil for a root page).
func (p Page) Parent(ctx context.Context) (*Page, error) { return find[Page](ctx, p.ParentID) }

// Children are the child pages.
func (p Page) Children() *model.Builder[Page] { return model.Query[Page]().WhereEq("parent_id", p.ID) }

// Parent is the parent category (nil for a root).
func (c Category) Parent(ctx context.Context) (*Category, error) {
	return find[Category](ctx, c.ParentID)
}

// Children are the child categories.
func (c Category) Children() *model.Builder[Category] {
	return model.Query[Category]().WhereEq("parent_id", c.ID)
}

// Commentable is the commented model.
func (c Comment) Commentable() Ref { return Ref{c.CommentableType, c.CommentableID} }

// Parent is the comment this one replies to.
func (c Comment) Parent(ctx context.Context) (*Comment, error) { return find[Comment](ctx, c.ParentID) }

// Replies are the replies to this comment.
func (c Comment) Replies() *model.Builder[Comment] {
	return model.Query[Comment]().WhereEq("parent_id", c.ID)
}

// Revisionable is the revised model.
func (r Revision) Revisionable() Ref { return Ref{r.RevisionableType, r.RevisionableID} }

// Seoable is the described model.
func (s Seo) Seoable() Ref { return Ref{s.SeoableType, s.SeoableID} }

// Items are every item, by order.
func (m Menu) Items() *model.Builder[MenuItem] {
	return model.Query[MenuItem]().WhereEq("menu_id", m.ID).OrderBy("order").OrderBy("id")
}

// RootItems are the top-level items, by order.
func (m Menu) RootItems() *model.Builder[MenuItem] { return m.Items().WhereNull("parent_id") }

// Menu is the item's menu.
func (i MenuItem) Menu(ctx context.Context) (Menu, error) { return model.Find[Menu](ctx, i.MenuID) }

// Parent is the parent item.
func (i MenuItem) Parent(ctx context.Context) (*MenuItem, error) {
	return find[MenuItem](ctx, i.ParentID)
}

// Children are the child items, by order.
func (i MenuItem) Children() *model.Builder[MenuItem] {
	return model.Query[MenuItem]().WhereEq("parent_id", i.ID).OrderBy("order").OrderBy("id")
}

// Linkable is the model this item links to.
func (i MenuItem) Linkable() *Ref {
	if i.LinkableType == nil || i.LinkableID == nil {
		return nil
	}
	return &Ref{*i.LinkableType, *i.LinkableID}
}

// LinkTo links the item to target (nil unlinks).
func (i *MenuItem) LinkTo(ctx context.Context, target *Ref) error {
	values := db.Values{"linkable_type": nil, "linkable_id": nil}
	if target != nil {
		values = db.Values{"linkable_type": target.Type, "linkable_id": target.ID}
	}
	return model.Update(ctx, i, values)
}

// Migrations creates the PHP package's eleven tables (cms_ prefix) plus cms_media, which
// replaces spatie/laravel-medialibrary's media table. Register adds them.
var Migrations = []db.Migration{{Name: "2026_12_09_000000_create_cms_tables", Run: func(ctx context.Context) error {
	tables := []struct {
		name string
		def  func(t *schema.Blueprint)
	}{
		{"cms_pages", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("parent_id").Nullable().References("cms_pages").NullOnDelete()
			t.JSON("title")
			t.JSON("slug")
			t.JSON("body")
			t.String("status").Default("draft")
			t.Integer("order").Unsigned().Default(0)
			t.Timestamp("published_at").Nullable()
			t.Timestamps()
		}},
		{"cms_posts", func(t *schema.Blueprint) {
			t.ID()
			t.BigInteger("author_id").Unsigned().Nullable().Index()
			t.JSON("title")
			t.JSON("slug")
			t.JSON("excerpt").Nullable()
			t.JSON("body")
			t.String("status").Default("draft")
			t.Timestamp("published_at").Nullable()
			t.Timestamps()
		}},
		{"cms_categories", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("parent_id").Nullable().References("cms_categories").NullOnDelete()
			t.JSON("name")
			t.JSON("slug")
			t.Integer("order").Unsigned().Default(0)
			t.Timestamps()
		}},
		{"cms_tags", func(t *schema.Blueprint) {
			t.ID()
			t.JSON("name")
			t.JSON("slug")
			t.Timestamps()
		}},
		{"cms_categorizables", func(t *schema.Blueprint) {
			t.ForeignID("category_id").References("cms_categories").CascadeOnDelete()
			t.Morphs("categorizable")
			t.Timestamps()
			t.Primary("category_id", "categorizable_id", "categorizable_type").Name("categorizables_primary")
		}},
		{"cms_taggables", func(t *schema.Blueprint) {
			t.ForeignID("tag_id").References("cms_tags").CascadeOnDelete()
			t.Morphs("taggable")
			t.Timestamps()
			t.Primary("tag_id", "taggable_id", "taggable_type").Name("taggables_primary")
		}},
		{"cms_comments", func(t *schema.Blueprint) {
			t.ID()
			t.Morphs("commentable")
			t.ForeignID("parent_id").Nullable().References("cms_comments").CascadeOnDelete()
			t.BigInteger("user_id").Unsigned().Nullable()
			t.String("author_name").Nullable()
			t.String("author_email").Nullable()
			t.Text("body")
			t.String("status").Default("pending")
			t.Timestamps()
		}},
		{"cms_revisions", func(t *schema.Blueprint) {
			t.ID()
			t.Morphs("revisionable")
			t.BigInteger("user_id").Unsigned().Nullable()
			t.JSON("data")
			t.Timestamps()
		}},
		{"cms_seo_metas", func(t *schema.Blueprint) {
			t.ID()
			t.Morphs("seoable")
			t.JSON("meta_title").Nullable()
			t.JSON("meta_description").Nullable()
			t.String("meta_image").Nullable()
			t.String("canonical_url").Nullable()
			t.Timestamps()
		}},
		{"cms_menus", func(t *schema.Blueprint) {
			t.ID()
			t.String("name")
			t.String("slug").Unique()
			t.String("location").Nullable()
			t.Timestamps()
		}},
		{"cms_menu_items", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("menu_id").References("cms_menus").CascadeOnDelete()
			t.ForeignID("parent_id").Nullable().References("cms_menu_items").CascadeOnDelete()
			t.JSON("label")
			t.String("url").Nullable()
			t.NullableMorphs("linkable")
			t.String("target").Default("_self")
			t.Integer("order").Unsigned().Default(0)
			t.Timestamps()
		}},
		{"cms_media", func(t *schema.Blueprint) {
			t.ID()
			t.Morphs("model")
			t.String("collection_name")
			t.String("disk")
			t.String("path").Nullable()
			t.String("file_name")
			t.String("mime_type")
			t.BigInteger("size").Unsigned()
			t.Integer("order_column").Unsigned().Default(0)
			t.Timestamps()
			t.Index("model_type", "model_id", "collection_name")
		}},
	}
	for _, table := range tables {
		if err := schema.Create(ctx, table.name, table.def); err != nil {
			return err
		}
	}
	return nil
}}}
