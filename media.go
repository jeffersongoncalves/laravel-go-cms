package cms

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Replaces spatie/laravel-medialibrary with a cms_media table of storage paths.

// ponytail: MIME from the extension, like a browser upload's type; sniff the bytes if needed.
var mimeTypes = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp",
	".gif": "image/gif", ".svg": "image/svg+xml", ".pdf": "application/pdf", ".txt": "text/plain",
	".mp4": "video/mp4",
}

func mimeType(fileName string) string {
	if m, ok := mimeTypes[strings.ToLower(path.Ext(fileName))]; ok {
		return m
	}
	return "application/octet-stream"
}

// URL is the file's URL on its disk.
func (m Media) URL(ctx context.Context) (string, error) {
	if m.Path == nil {
		return "", nil
	}
	return storage.Use(m.Disk).URL(ctx, *m.Path)
}

// Remove deletes the file and the row.
func (m Media) Remove(ctx context.Context) error {
	if m.Path != nil {
		if err := storage.Use(m.Disk).Delete(ctx, *m.Path); err != nil {
			return err
		}
	}
	return model.Delete(ctx, &m)
}

// Media are the files of a collection, in order.
func (r Ref) Media(collection string) *model.Builder[Media] {
	return model.Query[Media]().WhereEq("model_type", r.Type).WhereEq("model_id", r.ID).
		WhereEq("collection_name", collection).OrderBy("order_column").OrderBy("id")
}

// FirstMedia is the first file of a collection (nil when empty).
func (r Ref) FirstMedia(ctx context.Context, collection string) (*Media, error) {
	m, err := r.Media(collection).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// AddMedia stores a file in a collection; in a Single collection the previous files are removed.
// A type the collection doesn't accept is a 422.
func (r Ref) AddMedia(ctx context.Context, collection, fileName string, contents []byte) (Media, error) {
	cfg := From(ctx).config
	idx := slices.IndexFunc(cfg.MediaCollections, func(c MediaCollection) bool { return c.Name == collection })
	mime := mimeType(fileName)
	if idx >= 0 {
		if accepts := cfg.MediaCollections[idx].Accepts; len(accepts) > 0 && !slices.Contains(accepts, mime) {
			return Media{}, web.Errorf(422, "The %s collection does not accept %s files.", collection, mime)
		}
	}
	order, err := r.Media(collection).Count(ctx)
	if err != nil {
		return Media{}, err
	}
	m := Media{ModelType: r.Type, ModelID: r.ID, CollectionName: collection, Disk: cfg.MediaDisk,
		FileName: fileName, MimeType: mime, Size: int64(len(contents)), OrderColumn: order}
	if err := model.Create(ctx, &m); err != nil {
		return Media{}, err
	}
	p := fmt.Sprintf("cms/%d/%s", m.ID, fileName)
	if err := storage.Use(cfg.MediaDisk).Put(ctx, p, contents); err != nil {
		return Media{}, err
	}
	if err := model.Update(ctx, &m, db.Values{"path": p}); err != nil {
		return Media{}, err
	}
	if idx >= 0 && cfg.MediaCollections[idx].Single {
		older, err := r.Media(collection).WhereNe("id", m.ID).Get(ctx)
		if err != nil {
			return Media{}, err
		}
		for _, o := range older {
			if err := o.Remove(ctx); err != nil {
				return Media{}, err
			}
		}
	}
	return m, nil
}
