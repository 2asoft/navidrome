package persistence

import (
	"context"
	"encoding/json"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type mediaSegmentRepository struct {
	sqlRepository
}

type dbMediaSegment struct {
	*model.MediaSegment `structs:",flatten"`
	ProviderData        string `structs:"provider_data" json:"-"`
}

func (s *dbMediaSegment) PostScan() error {
	s.MediaSegment.ProviderData = json.RawMessage(s.ProviderData)
	return nil
}

func newDBMediaSegment(segment *model.MediaSegment) *dbMediaSegment {
	return &dbMediaSegment{MediaSegment: segment, ProviderData: string(segment.ProviderData)}
}

func newMediaSegmentRepository(ctx context.Context, db dbx.Builder) model.MediaSegmentRepository {
	r := &mediaSegmentRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "media_segment"
	r.registerModel(&model.MediaSegment{}, map[string]filterFunc{
		"library_id": libraryIdFilter,
	})
	return r
}

func (r *mediaSegmentRepository) Put(segment *model.MediaSegment) error {
	if err := segment.Validate(); err != nil {
		return err
	}
	if segment.CreatedAt.IsZero() {
		segment.CreatedAt = time.Now()
	}
	segment.UpdatedAt = time.Now()
	_, err := r.db.NewQuery(`
		INSERT INTO media_segment (
			media_file_id, library_id, source_path, source_media_file_id, start_ns, end_ns,
			start_frame75, end_frame75, provider_name, provider_key, provider_version,
			provider_data, created_at, updated_at
		) VALUES (
			{:media_file_id}, {:library_id}, {:source_path}, {:source_media_file_id}, {:start_ns}, {:end_ns},
			{:start_frame75}, {:end_frame75}, {:provider_name}, {:provider_key}, {:provider_version},
			{:provider_data}, {:created_at}, {:updated_at}
		) ON CONFLICT(media_file_id) DO UPDATE SET
			library_id = excluded.library_id,
			source_path = excluded.source_path,
			source_media_file_id = excluded.source_media_file_id,
			start_ns = excluded.start_ns,
			end_ns = excluded.end_ns,
			start_frame75 = excluded.start_frame75,
			end_frame75 = excluded.end_frame75,
			provider_name = excluded.provider_name,
			provider_key = excluded.provider_key,
			provider_version = excluded.provider_version,
			provider_data = excluded.provider_data,
			updated_at = excluded.updated_at
	`).Bind(dbx.Params{
		"media_file_id":        segment.MediaFileID,
		"library_id":           segment.LibraryID,
		"source_path":          segment.SourcePath,
		"source_media_file_id": segment.SourceMediaFileID,
		"start_ns":             segment.StartNS,
		"end_ns":               segment.EndNS,
		"start_frame75":        segment.StartFrame75,
		"end_frame75":          segment.EndFrame75,
		"provider_name":        segment.ProviderName,
		"provider_key":         segment.ProviderKey,
		"provider_version":     segment.ProviderVersion,
		"provider_data":        string(segment.ProviderData),
		"created_at":           segment.CreatedAt,
		"updated_at":           segment.UpdatedAt,
	}).WithContext(r.ctx).Execute()
	return err
}

func (r *mediaSegmentRepository) PutMany(segments []model.MediaSegment) error {
	for i := range segments {
		if err := r.Put(&segments[i]); err != nil {
			return err
		}
	}
	return nil
}

func (r *mediaSegmentRepository) Get(mediaFileID string) (*model.MediaSegment, error) {
	var res dbMediaSegment
	err := r.queryOne(r.newSelect().Columns("*").Where(Eq{"media_file_id": mediaFileID}), &res)
	return res.MediaSegment, err
}

func (r *mediaSegmentRepository) GetByMediaFileIDs(ids []string) (map[string]model.MediaSegment, error) {
	result := make(map[string]model.MediaSegment, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var res []dbMediaSegment
	if err := r.queryAll(r.newSelect().Columns("*").Where(Eq{"media_file_id": ids}), &res); err != nil {
		return nil, err
	}
	for _, segment := range res {
		result[segment.MediaFileID] = *segment.MediaSegment
	}
	return result, nil
}

func (r *mediaSegmentRepository) FindByProvider(providerName string, libraryID int, providerKeys []string) ([]model.MediaSegment, error) {
	if len(providerKeys) == 0 {
		return []model.MediaSegment{}, nil
	}
	var res []dbMediaSegment
	err := r.queryAll(r.newSelect().Columns("*").Where(And{
		Eq{"provider_name": providerName},
		Eq{"library_id": libraryID},
		Eq{"provider_key": providerKeys},
	}), &res)
	if err != nil {
		return nil, err
	}
	segments := make([]model.MediaSegment, 0, len(res))
	for _, segment := range res {
		segments = append(segments, *segment.MediaSegment)
	}
	return segments, nil
}

func (r *mediaSegmentRepository) Delete(mediaFileID string) error {
	return r.delete(Eq{"media_file_id": mediaFileID})
}

func (r *mediaSegmentRepository) DeleteByProviderKeys(providerName string, libraryID int, providerKeys []string) error {
	if len(providerKeys) == 0 {
		return nil
	}
	return r.delete(And{
		Eq{"provider_name": providerName},
		Eq{"library_id": libraryID},
		Eq{"provider_key": providerKeys},
	})
}

func (r *mediaSegmentRepository) MarkMissingProviderKeys(providerName string, libraryID int, providerKeys []string) error {
	if len(providerKeys) == 0 {
		return nil
	}
	_, err := r.executeSQL(Update("media_file").
		Set("missing", true).
		Set("updated_at", time.Now()).
		Where(Expr("id in (select media_file_id from media_segment where provider_name = ? and library_id = ? and provider_key in ("+placeholders(len(providerKeys))+"))", append([]any{providerName, libraryID}, stringsToAny(providerKeys)...)...)))
	return err
}

func (r *mediaSegmentRepository) MarkMissingExceptProviderKeys(providerName string, libraryID int, keepProviderKeys []string) error {
	where := "provider_name = ? and library_id = ?"
	args := []any{providerName, libraryID}
	if len(keepProviderKeys) > 0 {
		where += " and provider_key not in (" + placeholders(len(keepProviderKeys)) + ")"
		for _, key := range keepProviderKeys {
			args = append(args, key)
		}
	}
	_, err := r.executeSQL(Update("media_file").
		Set("missing", true).
		Set("updated_at", time.Now()).
		Where(Expr("id in (select media_file_id from media_segment where "+where+")", args...)))
	return err
}

func stringsToAny(values []string) []any {
	args := make([]any, len(values))
	for i, value := range values {
		args[i] = value
	}
	return args
}

func placeholders(count int) string {
	if count <= 0 {
		return ""
	}
	result := "?"
	for i := 1; i < count; i++ {
		result += ",?"
	}
	return result
}
