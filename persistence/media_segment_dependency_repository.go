package persistence

import (
	"context"
	"path"
	"strings"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type mediaSegmentDependencyRepository struct {
	sqlRepository
}

func newMediaSegmentDependencyRepository(ctx context.Context, db dbx.Builder) model.MediaSegmentDependencyRepository {
	r := &mediaSegmentDependencyRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "media_segment_dependency"
	r.registerModel(&model.MediaSegmentDependency{}, map[string]filterFunc{
		"library_id": libraryIdFilter,
	})
	return r
}

func (r *mediaSegmentDependencyRepository) PutMany(dependencies []model.MediaSegmentDependency) error {
	for i := range dependencies {
		dep := dependencies[i]
		_, err := r.db.NewQuery(`
			INSERT INTO media_segment_dependency (provider_name, provider_key, library_id, path, kind, size, mod_time, content_hash)
			VALUES ({:provider_name}, {:provider_key}, {:library_id}, {:path}, {:kind}, {:size}, {:mod_time}, {:content_hash})
			ON CONFLICT(provider_name, provider_key, library_id, path) DO UPDATE SET
				kind = excluded.kind,
				size = excluded.size,
				mod_time = excluded.mod_time,
				content_hash = excluded.content_hash
		`).Bind(dbx.Params{
			"provider_name": dep.ProviderName,
			"provider_key":  dep.ProviderKey,
			"library_id":    dep.LibraryID,
			"path":          dep.Path,
			"kind":          dep.Kind,
			"size":          dep.Size,
			"mod_time":      dep.ModTime,
			"content_hash":  dep.ContentHash,
		}).WithContext(r.ctx).Execute()
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *mediaSegmentDependencyRepository) FindByFolder(libraryID int, folderPath string) ([]model.MediaSegmentDependency, error) {
	folderPath = path.Clean(strings.ReplaceAll(folderPath, `\`, "/"))
	if folderPath == "." {
		folderPath = ""
	}
	prefix := folderPath
	if prefix != "" {
		prefix += "/"
	}
	var res []model.MediaSegmentDependency
	err := r.queryAll(r.newSelect().Columns("*").Where(And{
		Eq{"library_id": libraryID},
		Or{Eq{"path": folderPath}, Like{"path": prefix + "%"}},
	}), &res)
	return res, err
}

func (r *mediaSegmentDependencyRepository) FindByProviderKey(providerName string, libraryID int, providerKey string) ([]model.MediaSegmentDependency, error) {
	var res []model.MediaSegmentDependency
	err := r.queryAll(r.newSelect().Columns("*").Where(And{
		Eq{"provider_name": providerName},
		Eq{"library_id": libraryID},
		Eq{"provider_key": providerKey},
	}), &res)
	return res, err
}

func (r *mediaSegmentDependencyRepository) DeleteByProviderKeys(providerName string, libraryID int, providerKeys []string) error {
	if len(providerKeys) == 0 {
		return nil
	}
	return r.delete(And{
		Eq{"provider_name": providerName},
		Eq{"library_id": libraryID},
		Eq{"provider_key": providerKeys},
	})
}
