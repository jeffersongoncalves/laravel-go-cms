package cms

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// The PHP traits (HasComments, HasSeo, HasRevisions, Categorizable, Taggable), as methods of Ref.

// Comments are every comment on the model.
func (r Ref) Comments() *model.Builder[Comment] {
	return model.Query[Comment]().WhereEq("commentable_type", r.Type).WhereEq("commentable_id", r.ID)
}

// ApprovedComments are the approved comments.
func (r Ref) ApprovedComments() *model.Builder[Comment] {
	return r.Comments().WhereEq("status", CommentApproved)
}

// AddComment stores c (its commentable columns are set from r).
func (r Ref) AddComment(ctx context.Context, c Comment) (Comment, error) {
	c.CommentableType, c.CommentableID = r.Type, r.ID
	err := model.Create(ctx, &c)
	return c, err
}

// Seo is the model's SEO metadata (nil when there is none).
func (r Ref) Seo(ctx context.Context) (*Seo, error) {
	s, err := model.Query[Seo]().WhereEq("seoable_type", r.Type).WhereEq("seoable_id", r.ID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// FillSeo creates or replaces the model's SEO metadata with data's four meta columns.
func (r Ref) FillSeo(ctx context.Context, data Seo) (Seo, error) {
	current, err := r.Seo(ctx)
	if err != nil {
		return Seo{}, err
	}
	if current != nil {
		err = model.Update(ctx, current, db.Values{
			"meta_title": data.MetaTitle, "meta_description": data.MetaDescription,
			"meta_image": data.MetaImage, "canonical_url": data.CanonicalURL,
		})
		return *current, err
	}
	data.ID, data.SeoableType, data.SeoableID = 0, r.Type, r.ID
	err = model.Create(ctx, &data)
	return data, err
}

// Revisions are the model's revisions, newest first.
func (r Ref) Revisions() *model.Builder[Revision] {
	return model.Query[Revision]().WhereEq("revisionable_type", r.Type).WhereEq("revisionable_id", r.ID).
		OrderByDesc("created_at").OrderByDesc("id")
}

func pivot(table, morph string, r Ref) *db.Query {
	return db.Table(table).WhereEq(morph+"_type", r.Type).WhereEq(morph+"_id", r.ID)
}

func attach(ctx context.Context, table, key, morph string, r Ref, id int64) error {
	now := date.Now(ctx).UTC()
	return db.Table(table).Insert(ctx, db.Values{
		key: id, morph + "_type": r.Type, morph + "_id": r.ID, "created_at": now, "updated_at": now,
	})
}

func detach(ctx context.Context, table, key, morph string, r Ref, id int64) error {
	_, err := pivot(table, morph, r).WhereEq(key, id).Delete(ctx)
	return err
}

// Categories are the model's categories.
func (r Ref) Categories(ctx context.Context) ([]Category, error) {
	ids, err := pivot("cms_categorizables", "categorizable", r).Pluck[int64](ctx, "category_id")
	if err != nil {
		return nil, err
	}
	return model.Query[Category]().WhereIn("id", ids).OrderBy("id").Get(ctx)
}

// AttachCategory attaches a category (an error when it already is).
func (r Ref) AttachCategory(ctx context.Context, categoryID int64) error {
	return attach(ctx, "cms_categorizables", "category_id", "categorizable", r, categoryID)
}

// DetachCategory detaches a category.
func (r Ref) DetachCategory(ctx context.Context, categoryID int64) error {
	return detach(ctx, "cms_categorizables", "category_id", "categorizable", r, categoryID)
}

// Tags are the model's tags.
func (r Ref) Tags(ctx context.Context) ([]Tag, error) {
	ids, err := pivot("cms_taggables", "taggable", r).Pluck[int64](ctx, "tag_id")
	if err != nil {
		return nil, err
	}
	return model.Query[Tag]().WhereIn("id", ids).OrderBy("id").Get(ctx)
}

// AttachTag attaches a tag (an error when it already is).
func (r Ref) AttachTag(ctx context.Context, tagID int64) error {
	return attach(ctx, "cms_taggables", "tag_id", "taggable", r, tagID)
}

// DetachTag detaches a tag.
func (r Ref) DetachTag(ctx context.Context, tagID int64) error {
	return detach(ctx, "cms_taggables", "tag_id", "taggable", r, tagID)
}

// Revisions: the tracked columns are the PHP $fillable ones.
var (
	pageTracked = []string{"parent_id", "title", "slug", "body", "status", "order", "published_at"}
	postTracked = []string{"author_id", "title", "slug", "excerpt", "body", "status", "published_at"}
)

// Updating stores the previous values of the changed tracked columns as a revision.
func (p *Page) Updating(ctx context.Context, values db.Values) error {
	return snapshot(ctx, p.Morph(), p, values, pageTracked)
}

// Updating stores the previous values of the changed tracked columns as a revision.
func (p *Post) Updating(ctx context.Context, values db.Values) error {
	return snapshot(ctx, p.Morph(), p, values, postTracked)
}

// RestoreRevision writes back the values a revision of this page holds (taking a new revision
// of the current values on the way, as the PHP package does).
func (p *Page) RestoreRevision(ctx context.Context, revisionID int64) error {
	return restore(ctx, p.Morph(), p, revisionID, pageTracked)
}

// RestoreRevision writes back the values a revision of this post holds.
func (p *Post) RestoreRevision(ctx context.Context, revisionID int64) error {
	return restore(ctx, p.Morph(), p, revisionID, postTracked)
}

// fields maps json tags (= column names) to the struct's field values.
func fields(m any) map[string]reflect.Value {
	v := reflect.ValueOf(m).Elem()
	out := map[string]reflect.Value{}
	for i := range v.NumField() {
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		out[name] = v.Field(i)
	}
	return out
}

func canonical(v any) (any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	err = json.Unmarshal(raw, &out)
	return out, err
}

func snapshot(ctx context.Context, owner Ref, current any, values db.Values, tracked []string) error {
	old := fields(current)
	data := map[string]any{}
	for _, col := range tracked {
		next, ok := values[col]
		if !ok {
			continue
		}
		before, err := canonical(old[col].Interface())
		if err != nil {
			return err
		}
		after, err := canonical(next)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(before, after) {
			data[col] = before
		}
	}
	if len(data) == 0 {
		return nil
	}
	return model.Create(ctx, &Revision{RevisionableType: owner.Type, RevisionableID: owner.ID,
		Data: db.JSON[map[string]any]{V: data}})
}

func restore[T any](ctx context.Context, owner Ref, m *T, revisionID int64, tracked []string) error {
	revision, err := owner.Revisions().WhereEq("id", revisionID).First(ctx)
	if err != nil {
		return err // *db.NotFoundError (a 404) when it isn't this model's
	}
	raw, err := json.Marshal(revision.Data.V)
	if err != nil {
		return err
	}
	var decoded T
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return err
	}
	from := fields(&decoded)
	values := db.Values{}
	for _, col := range tracked {
		if _, ok := revision.Data.V[col]; ok {
			values[col] = from[col].Interface()
		}
	}
	return model.Update(ctx, m, values)
}
